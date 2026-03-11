package lsp

import (
	"context"
	"strings"

	"robslove.com/mir996/lsp/protocol"
	"robslove.com/mir996/lsp/util"
)

func (l *LspServer) TextDocumentComplete(ctx context.Context, vs protocol.CompletionParams) (result interface{}, err error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	path := VscodeURIToPath(string(vs.TextDocument.URI))
	if !util.IsLuaFile(path) {
		return nil, nil
	}

	items := []protocol.CompletionItem{}

	pos := vs.Position
	content, ok := __fileCaches[path]
	word, _ := getCompletionWord(content, pos)

	module := _path2Moudle(path)
	filestruct, ok := _module2Struct(module)
	if ok {
		items = append(items, getModuleCompletionItems(filestruct, word, true)...)
	}

	return protocol.CompletionList{
		IsIncomplete: false,
		Items:        items,
	}, nil
}

func getCompletionWord(content []byte, pos protocol.Position) (string, int) {
	line := uint32(pos.Line)
	char := uint32(pos.Character)

	offset, err := util.OffsetForPosition(content, int(line), int(char))
	if err != nil {
		return "", 0
	}

	word := ""
	wordStart := offset

	for i := offset - 1; i >= 0; i-- {
		c := content[i]
		if isWordChar(c) {
			word = string(c) + word
			wordStart = i
		} else {
			break
		}
	}

	return word, wordStart
}

func isWordChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

func matchesPrefix(str, prefix string) bool {
	if prefix == "" {
		return true
	}
	return strings.HasPrefix(strings.ToLower(str), strings.ToLower(prefix))
}

func getModuleCompletionItems(filestruct FileStruct, prefix string, filter bool) []protocol.CompletionItem {
	items := []protocol.CompletionItem{}

	for _, modulename := range filestruct.modulenames {
		if filter && !matchesPrefix(modulename, prefix) {
			continue
		}
		items = append(items, protocol.CompletionItem{
			Label:        modulename,
			LabelDetails: &protocol.CompletionItemLabelDetails{Description: "Module"},
			InsertText:   modulename,
			Kind:         protocol.ModuleCompletion,
			Detail:       "Module",
			SortText:     "2_" + modulename,
		})
	}

	for name := range filestruct.submodules {
		if filter && !matchesPrefix(name, prefix) {
			continue
		}
		items = append(items, protocol.CompletionItem{
			Label:        name,
			LabelDetails: &protocol.CompletionItemLabelDetails{Description: "Imported Module"},
			InsertText:   name,
			Kind:         protocol.ModuleCompletion,
			Detail:       "Imported Module",
			SortText:     "2_" + name,
		})
	}

	return items
}
