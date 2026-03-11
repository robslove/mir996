package lsp

import (
	"bytes"
	"context"
	"os"
	"strings"

	"github.com/yuin/gopher-lua/ast"
	"github.com/yuin/gopher-lua/parse"
	"robslove.com/mir996/lsp/protocol"
	"robslove.com/mir996/lsp/util"
)

func (l *LspServer) TextDocumentInlayHint(ctx context.Context, vs protocol.InlayHintParams) (hints []interface{}, err error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	path := VscodeURIToPath(string(vs.TextDocument.URI))
	if !util.IsLuaFile(path) {
		return nil, nil
	}

	// 读取缓存，缓存不存在时再读取磁盘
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

	paramInfos := collectCallArgInfos(content, path)
	if len(paramInfos) == 0 {
		return nil, nil
	}

	result := make([]interface{}, 0, len(paramInfos))
	for _, info := range paramInfos {
		paramInfos := funcInfoByFunc[info.funcName].Params
		if len(paramInfos) == 0 || info.argIndex < 0 || info.argIndex >= len(paramInfos) {
			continue
		}
		labelValue := strings.TrimSpace(paramInfos[info.argIndex].Name)
		if labelValue == "" {
			continue
		}

		pos := positionForOffset(content, info.offset)
		// 仅返回请求范围内的提示，避免全量扫描返回
		if !positionInRange(pos, vs.Range) {
			continue
		}
		result = append(result, protocol.InlayHint{
			Position: &pos,
			Label: []protocol.InlayHintLabelPart{
				{Value: labelValue + ": "},
			},
			Kind: protocol.Parameter,
		})
	}

	return result, nil
}

func collectCallArgInfos(content []byte, path string) []callArgInfo {
	if len(content) == 0 {
		return nil
	}

	scanner := parse.NewScanner(bytes.NewReader(content), path)
	lexer := &parse.Lexer{PrevTokenType: parse.TNil, Token: ast.Token{Str: ""}}
	lineOffsets := buildLineOffsetsForScanner(content)
	result := []callArgInfo{}
	// 进入函数参数列表后，要跳过其中的逗号和括号
	awaitingFuncParams := false
	funcParamDepth := 0
	// 调用栈：记录每个调用的括号深度和参数起始状态
	callStack := []callContext{}
	prevTokenType := 0
	lastCallableName := ""
	awaitingMemberName := false

	for {
		tok, err := scanner.Scan(lexer)
		if err != nil {
			return nil
		}
		if tok.Type == parse.EOF {
			break
		}

		if funcParamDepth > 0 {
			switch tok.Type {
			case '(':
				funcParamDepth++
			case ')':
				funcParamDepth--
			}
			prevTokenType = tok.Type
			lexer.PrevTokenType = tok.Type
			continue
		}

		if awaitingFuncParams {
			switch tok.Type {
			case '(':
				funcParamDepth = 1
				awaitingFuncParams = false
			}
			prevTokenType = tok.Type
			lexer.PrevTokenType = tok.Type
			continue
		}

		for i := 0; i < len(callStack); i++ {
			// 只处理当前层的参数起始位置
			if callStack[i].parenDepth == 1 {
				if tok.Type == ',' {
					callStack[i].expectingArgStart = true
					continue
				}
				if callStack[i].expectingArgStart && tok.Type != ')' {
					offset := offsetForTokenPosition(lineOffsets, tok.Pos, len(content))
					result = append(result, callArgInfo{
						offset:   offset,
						funcName: callStack[i].funcName,
						argIndex: callStack[i].argIndex,
					})
					callStack[i].expectingArgStart = false
					callStack[i].argIndex++
				}
			}
		}

		switch tok.Type {
		case '(':
			for i := 0; i < len(callStack); i++ {
				callStack[i].parenDepth++
			}
			if isCallTarget(prevTokenType) {
				funcName := ""
				if prevTokenType == parse.TIdent {
					funcName = lastCallableName
				}
				callStack = append(callStack, callContext{parenDepth: 1, expectingArgStart: true, funcName: funcName, argIndex: 0})
			}
		case ')':
			for i := 0; i < len(callStack); i++ {
				callStack[i].parenDepth--
			}
			for len(callStack) > 0 && callStack[len(callStack)-1].parenDepth == 0 {
				callStack = callStack[:len(callStack)-1]
			}
		case parse.TFunction:
			awaitingFuncParams = true
		case parse.TIdent:
			if awaitingMemberName {
				lastCallableName = tok.Str
				awaitingMemberName = false
			} else {
				lastCallableName = tok.Str
			}
		case '.', ':':
			awaitingMemberName = true
		}

		prevTokenType = tok.Type
		lexer.PrevTokenType = tok.Type
	}

	return result
}

type callContext struct {
	parenDepth        int
	expectingArgStart bool
	funcName          string
	argIndex          int
}

type callArgInfo struct {
	offset   int
	funcName string
	argIndex int
}

func isCallTarget(tokType int) bool {
	switch tokType {
	case parse.TIdent, ')', ']', '}', parse.TString, parse.TNumber:
		return true
	default:
		return false
	}
}

func buildLineOffsetsForScanner(content []byte) []int {
	lineOffsets := []int{0}
	for i := 0; i < len(content); i++ {
		ch := content[i]
		if ch != '\n' && ch != '\r' {
			continue
		}
		// 兼容 CRLF/LF/CR
		if i+1 < len(content) && ((ch == '\n' && content[i+1] == '\r') || (ch == '\r' && content[i+1] == '\n')) {
			i++
		}
		if i+1 < len(content) {
			lineOffsets = append(lineOffsets, i+1)
		}
	}
	return lineOffsets
}

func offsetForTokenPosition(lineOffsets []int, pos ast.Position, contentLen int) int {
	lineIndex := pos.Line - 1
	if lineIndex < 0 {
		return 0
	}
	if lineIndex >= len(lineOffsets) {
		return contentLen
	}
	column := pos.Column
	if column > 0 {
		column--
	}
	// 将行列转换为字节偏移
	offset := lineOffsets[lineIndex] + column
	if offset > contentLen {
		return contentLen
	}
	return offset
}

func positionForOffset(content []byte, offset int) protocol.Position {
	line := uint32(0)
	col := uint32(0)
	curOffset := 0

	getCharBytes := func(b byte) int {
		num := 0
		for b&(1<<uint32(7-num)) != 0 {
			num++
		}
		return num
	}

	for i := 0; i < len(content) && curOffset < offset; i++ {
		curChar := content[i]
		if curChar > 127 {
			// UTF-8 多字节字符，按字节推进偏移
			charBytes := getCharBytes(curChar)
			i += charBytes - 1
			curOffset += charBytes - 1
		}
		curOffset++
		if curChar == '\n' || curChar == '\r' {
			if i+1 < len(content) {
				next := content[i+1]
				if (curChar == '\n' && next == '\r') || (curChar == '\r' && next == '\n') {
					i++
					curOffset++
				}
			}
			line++
			col = 0
		} else {
			col++
		}
	}

	return protocol.Position{Line: line, Character: col}
}

func positionInRange(pos protocol.Position, r protocol.Range) bool {
	// 闭区间判断：Start <= pos <= End
	if pos.Line < r.Start.Line || pos.Line > r.End.Line {
		return false
	}
	if pos.Line == r.Start.Line && pos.Character < r.Start.Character {
		return false
	}
	if pos.Line == r.End.Line && pos.Character > r.End.Character {
		return false
	}
	return true
}
