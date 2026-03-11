package lsp

import (
	"context"
	"os"

	"robslove.com/mir996/lsp/codeformat"
	"robslove.com/mir996/lsp/protocol"
)

// 文件格式化
func (l *LspServer) TextDocumentFormatting(ctx context.Context, vs protocol.DocumentFormattingParams) (edits []protocol.TextEdit, err error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	uri := string(vs.TextDocument.URI)
	path := VscodeURIToPath(uri)

	var doc string
	cached, ok := __fileCaches[path]
	if ok {
		doc = string(cached)
	} else {
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil, readErr
		}
		doc = string(content)
	}

	// Map LSP formatting options to C library options
	var useTabs uint8 = 0
	if !vs.Options.InsertSpaces {
		useTabs = 1
	}
	var insertFinalNewline uint8 = 0
	if vs.Options.InsertFinalNewline {
		insertFinalNewline = 1
	}

	formatOptions := codeformat.FormattingOptions{
		IndentSize:         vs.Options.TabSize,
		UseTabs:            useTabs, // LSP uses InsertSpaces, C uses UseTabs (inverse)
		InsertFinalNewline: insertFinalNewline,
		NonStandardSymbol:  0, // Default to false
	}

	// Call the C library to format the code
	formattedCode, err := codeformat.ReformatLuaCode(doc, path, formatOptions)
	if err != nil {
		return nil, err
	}

	if formattedCode != "" {
		__fileCaches[path] = []byte(formattedCode)

		var diagnostics protocol.PublishDiagnosticsParams
		diagnostics.URI = vs.TextDocument.URI
		diagnostics.Diagnostics = []protocol.Diagnostic{}
		_luaCheck([]byte(formattedCode), &diagnostics)
		l.publishDiagnostics(ctx, diagnostics)
	}

	// If formatting returned empty or unchanged, return empty edits
	if formattedCode == "" || formattedCode == doc {
		return nil, nil
	}

	// Create a TextEdit that replaces the entire document
	// LSP expects edits to be in reverse order (from end to start)
	// For full document replacement, we replace from (0,0) to end of document
	endPos := documentEndPosition(doc)
	edit := protocol.TextEdit{
		Range: protocol.Range{
			Start: protocol.Position{
				Line:      0,
				Character: 0,
			},
			End: endPos,
		},
		NewText: formattedCode,
	}

	return []protocol.TextEdit{edit}, nil
}

func documentEndPosition(doc string) protocol.Position {
	line := uint32(0)
	col := uint32(0)
	contents := []byte(doc)

	getCharBytes := func(b byte) int {
		num := 0
		for b&(1<<uint32(7-num)) != 0 {
			num++
		}
		return num
	}

	for i := 0; i < len(contents); i++ {
		curChar := contents[i]
		if curChar > 127 {
			charBytes := getCharBytes(curChar)
			i += charBytes - 1
		}
		if curChar == '\n' {
			line++
			col = 0
		} else {
			col++
		}
	}

	return protocol.Position{
		Line:      line,
		Character: col,
	}
}
