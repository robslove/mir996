package lsp

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"
	"robslove.com/mir996/lsp/protocol"
	"robslove.com/mir996/lsp/util"
)

func (l *LspServer) TextDocumentDidOpen(ctx context.Context, vs protocol.DidOpenTextDocumentParams) error {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	path := VscodeURIToPath(string(vs.TextDocument.URI))

	if !util.IsLuaFile(path) ||
		strings.Contains(path, "pb/proto/") ||
		strings.Contains(path, "protobuf.lua") {
		return nil
	}

	if strings.HasPrefix(filepath.Base(path), "UIE") {
		return nil
	}

	content := util.StringToBytes(vs.TextDocument.Text)
	__fileCaches[path] = content

	var diagnostics protocol.PublishDiagnosticsParams
	diagnostics.URI = vs.TextDocument.URI
	diagnostics.Diagnostics = []protocol.Diagnostic{}
	_luaCheck(content, &diagnostics)
	l.publishDiagnostics(ctx, diagnostics)

	return nil
}

func (l *LspServer) TextDocumentDidClose(ctx context.Context, vs protocol.DidCloseTextDocumentParams) error {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	path := VscodeURIToPath(string(vs.TextDocument.URI))
	delete(__fileCaches, path)

	return nil
}

func (l *LspServer) TextDocumentDidChange(ctx context.Context, vs protocol.DidChangeTextDocumentParams) error {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	path := VscodeURIToPath(string(vs.TextDocument.URI))
	content, ok := __fileCaches[path]
	if !ok {
		return nil
	}

	changeContents, err := _applyContentChanges(content, vs.ContentChanges)
	if err != nil {
		log.Errorf("path=%s errInfo=%s", path, err.Error())
		return nil
	}

	__fileCaches[path] = changeContents

	return nil
}

// updates `content` based on `changes`
func _applyContentChanges(content []byte, changes []protocol.TextDocumentContentChangeEvent) ([]byte, error) {
	for _, change := range changes {
		if change.Range == nil && change.RangeLength == 0 {
			content = []byte(change.Text) // new full content
			continue
		}

		start, end, err := offsetForStartAndEnd(content, change.Range.Start, change.Range.End)
		if err != nil {
			return nil, fmt.Errorf("invalid position %q : %s", change.Range.Start, err.Error())
		}

		if start < 0 || end > len(content) || end < start {
			return nil, fmt.Errorf(" for out of range position %q", change.Range)
		}
		// Try avoid doing too many allocations, so use bytes.Buffer
		b := &bytes.Buffer{}
		b.Grow(start + len(change.Text) + len(content) - end)
		b.Write(content[:start])
		b.WriteString(change.Text)
		b.Write(content[end:])
		content = b.Bytes()
	}

	return content, nil
}

func (l *LspServer) TextDocumentDidSave(ctx context.Context, vs protocol.DidSaveTextDocumentParams) error {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	path := VscodeURIToPath(string(vs.TextDocument.URI))
	if !util.IsLuaFile(path) ||
		strings.Contains(path, "pb/proto/") ||
		strings.Contains(path, "protobuf.lua") {
		return nil
	}

	if strings.HasPrefix(filepath.Base(path), "UIE") {
		return nil
	}

	_handleFile(path, true)

	return nil
}
