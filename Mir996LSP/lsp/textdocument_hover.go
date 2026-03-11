package lsp

import (
	"context"
	"os"
	"strings"

	"robslove.com/mir996/lsp/protocol"
	"robslove.com/mir996/lsp/util"
)

type hoverParams struct {
	protocol.TextDocumentPositionParams
	// LuaLS sends a non-standard `level` to expand table hover.
	Level int `json:"level,omitempty"`
}

func (l *LspServer) TextDocumentHover(ctx context.Context, vs hoverParams) (hover interface{}, err error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	path := VscodeURIToPath(string(vs.TextDocument.URI))
	if !util.IsLuaFile(path) {
		return nil, nil
	}

	level := vs.Level
	if level <= 0 {
		level = 1
	}

	content, ok := __fileCaches[path]
	if !ok {
		fileContent, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil, readErr
		}
		content = fileContent
	}

	funcInfoByFunc, typeErr := util.LoadExeLuaFuncInfos()
	if typeErr != nil || len(funcInfoByFunc) == 0 {
		return nil, nil
	}

	offset, _, offErr := offsetForStartAndEnd(content, vs.Position, vs.Position)
	if offErr != nil {
		return nil, nil
	}

	token, tokenRange := extractHoverTokenWithRange(content, offset)
	if token == "" {
		return nil, nil
	}

	info, ok := funcInfoByFunc[token]
	if !ok {
		if idx := strings.LastIndexAny(token, ".:"); idx >= 0 && idx+1 < len(token) {
			info, ok = funcInfoByFunc[token[idx+1:]]
		}
	}
	if ok {
		markdown := buildHoverMarkdown(info)
		if markdown != "" {
			return map[string]interface{}{
				"contents": protocol.MarkupContent{Kind: protocol.MarkupKind("markdown"), Value: markdown},
				"range":    tokenRange,
				"maxLevel": 1,
			}, nil
		}
	}

	defInfo, ok := util.FindDefInfoByName(token)
	if !ok {
		if idx := strings.LastIndexAny(token, ".:"); idx >= 0 && idx+1 < len(token) {
			suffix := token[idx+1:]
			defs := util.FindDefInfosBySuffix(suffix)
			if len(defs) == 1 {
				defInfo = defs[0]
				ok = true
			}
		}
	}
	if ok {
		if !isDefTable(defInfo) {
			markdown := buildHoverMarkdownForDef(defInfo)
			if markdown != "" {
				return map[string]interface{}{
					"contents": protocol.MarkupContent{Kind: protocol.MarkupKind("markdown"), Value: markdown},
					"range":    tokenRange,
					"maxLevel": 1,
				}, nil
			}
		}
	}

	defs := util.FindDefInfosByPrefix(token)
	if len(defs) == 0 {
		return nil, nil
	}

	markdown, maxLevel := buildHoverMarkdownForDefs(token, defs, level)
	if markdown == "" {
		return nil, nil
	}

	return map[string]interface{}{
		"contents": protocol.MarkupContent{Kind: protocol.MarkupKind("markdown"), Value: markdown},
		"range":    tokenRange,
		"maxLevel": maxLevel,
	}, nil
}

func extractHoverTokenWithRange(content []byte, offset int) (string, protocol.Range) {
	if len(content) == 0 {
		return "", protocol.Range{}
	}
	if offset >= len(content) {
		offset = len(content) - 1
	}
	if offset < 0 {
		return "", protocol.Range{}
	}
	if !isHoverIdentChar(content[offset]) && offset > 0 {
		offset--
	}
	if offset < 0 || !isHoverIdentChar(content[offset]) {
		return "", protocol.Range{}
	}

	start := offset
	for start > 0 && isHoverIdentChar(content[start-1]) {
		start--
	}
	end := offset
	for end+1 < len(content) && isHoverIdentChar(content[end+1]) {
		end++
	}

	fullToken := content[start : end+1]
	fullStr := string(fullToken)
	offsetWithinToken := offset - start

	splitIndex := len(fullStr)
	for i := offsetWithinToken; i < len(fullStr); i++ {
		if fullStr[i] == '.' || fullStr[i] == ':' {
			splitIndex = i
			break
		}
	}

	resultToken := fullStr[:splitIndex]
	if resultToken == "" {
		return "", protocol.Range{}
	}

	// LSP ranges are end-exclusive.
	tokenEndExclusive := start + splitIndex

	startLine, startChar := positionFromOffset(content, start)
	endLine, endChar := positionFromOffset(content, tokenEndExclusive)

	return resultToken, protocol.Range{
		Start: protocol.Position{
			Line:      uint32(startLine),
			Character: uint32(startChar),
		},
		End: protocol.Position{
			Line:      uint32(endLine),
			Character: uint32(endChar),
		},
	}
}

func positionFromOffset(content []byte, offset int) (line, character int) {
	if offset <= 0 {
		return 0, 0
	}
	if offset > len(content) {
		offset = len(content)
	}

	getCharBytes := func(b byte) int {
		num := 0
		for b&(1<<uint32(7-num)) != 0 {
			num++
		}
		return num
	}

	line = 0
	character = 0
	curOffset := 0
	for i := 0; i < len(content) && curOffset < offset; i++ {
		cur := content[i]
		if cur > 127 {
			// UTF-8 multibyte character counts as 1 column.
			charBytes := getCharBytes(cur)
			i += charBytes - 1
			curOffset += charBytes - 1
		}

		curOffset++
		if cur == '\n' || cur == '\r' {
			// Treat CRLF as a single newline.
			if i+1 < len(content) && curOffset < offset {
				next := content[i+1]
				if (cur == '\n' && next == '\r') || (cur == '\r' && next == '\n') {
					i++
					curOffset++
				}
			}
			line++
			character = 0
			continue
		}
		character++
	}
	return line, character
}

func isHoverIdentChar(ch byte) bool {
	return util.IsLetter(ch) || util.IsDigit(ch) || ch == '_' || ch == '.' || ch == ':'
}

func buildHoverMarkdownForDefs(prefix string, defs []util.LuaDefInfo, level int) (markdown string, maxLevel int) {
	if prefix == "" || len(defs) == 0 {
		return "", 1
	}
	if level <= 0 {
		level = 1
	}

	prefixDot := prefix + "."
	prefixColon := prefix + ":"

	type entry struct {
		rest  string
		depth int
		def   util.LuaDefInfo
	}

	entries := make([]entry, 0, len(defs))
	maxDepth := 0
	for _, def := range defs {
		rest := ""
		switch {
		case strings.HasPrefix(def.Name, prefixDot):
			rest = strings.TrimPrefix(def.Name, prefixDot)
		case strings.HasPrefix(def.Name, prefixColon):
			rest = strings.TrimPrefix(def.Name, prefixColon)
		default:
			continue
		}
		rest = strings.TrimSpace(rest)
		if rest == "" {
			continue
		}
		depth := strings.Count(rest, ".") + strings.Count(rest, ":")
		if depth > maxDepth {
			maxDepth = depth
		}
		entries = append(entries, entry{rest: rest, depth: depth, def: def})
	}

	maxLevel = maxDepth + 1
	if maxLevel < 1 {
		maxLevel = 1
	}

	filtered := make([]entry, 0, len(entries))
	for _, e := range entries {
		if e.depth <= level-1 {
			filtered = append(filtered, e)
		}
	}
	if len(filtered) == 0 {
		return "", maxLevel
	}

	lines := make([]string, 0, len(filtered)+4)
	lines = append(lines, "```lua")
	lines = append(lines, prefix+": {")
	for _, e := range filtered {
		indent := strings.Repeat("    ", e.depth+1)
		lines = append(lines, indent+formatHoverEntry(e.rest, e.def))
	}
	lines = append(lines, "}")
	lines = append(lines, "```")

	return strings.Join(lines, "\n"), maxLevel
}

func formatHoverEntry(rest string, def util.LuaDefInfo) string {
	val := "unknown"
	if def.Kind == "function" {
		val = "function"
	} else if def.Signature != "" {
		if idx := strings.Index(def.Signature, "="); idx >= 0 {
			rhs := strings.TrimSpace(def.Signature[idx+1:])
			switch {
			case rhs == "{}" || strings.HasPrefix(rhs, "{"):
				val = "table"
			case strings.HasPrefix(rhs, "function"):
				val = "function"
			case rhs == "nil":
				val = "nil"
			case rhs != "":
				val = rhs
			}
		}
	}

	comment := ""
	if len(def.DocLines) > 0 {
		comment = " -- " + strings.TrimSpace(def.DocLines[0])
	}

	return rest + ": " + val + comment
}

func buildHoverMarkdown(info util.LuaFuncInfo) string {
	sig := buildHoverSignature(info)
	if sig == "" && len(info.DocLines) == 0 && len(info.Returns) == 0 {
		return ""
	}

	lines := []string{}
	if sig != "" {
		lines = append(lines, "```lua", sig, "```")
	}
	if len(info.DocLines) > 0 {
		lines = append(lines, strings.Join(info.DocLines, "  \n"))
	}

	return strings.Join(lines, "\n")
}

func buildHoverMarkdownForDef(def util.LuaDefInfo) string {
	if def.Signature == "" && len(def.DocLines) == 0 {
		return ""
	}

	lines := []string{}
	if def.Signature != "" {
		lines = append(lines, "```lua", def.Signature, "```")
	}
	if len(def.DocLines) > 0 {
		lines = append(lines, strings.Join(def.DocLines, "  \n"))
	}

	return strings.Join(lines, "\n")
}

func isDefTable(def util.LuaDefInfo) bool {
	if def.Signature == "" || def.Kind == "function" {
		return false
	}
	idx := strings.Index(def.Signature, "=")
	if idx < 0 {
		return false
	}
	rhs := strings.TrimSpace(def.Signature[idx+1:])
	return rhs == "{}" || strings.HasPrefix(rhs, "{")
}

func buildHoverSignature(info util.LuaFuncInfo) string {
	if info.Name == "" {
		return ""
	}
	params := make([]string, 0, len(info.Params))
	for _, param := range info.Params {
		if param.TypeName != "" {
			params = append(params, param.Name+": "+param.TypeName)
		} else {
			params = append(params, param.Name)
		}
	}
	sig := info.Name + "(" + strings.Join(params, ", ") + ")"
	if len(info.Returns) > 0 {
		sig += " -> " + strings.Join(info.Returns, ", ")
	}
	return sig
}
