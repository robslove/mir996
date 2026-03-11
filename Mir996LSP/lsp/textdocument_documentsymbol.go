package lsp

import (
	"context"

	"robslove.com/mir996/lsp/protocol"
)

func (l *LspServer) TextDocumentSymbol(ctx context.Context, params protocol.DocumentSymbolParams) (symbols []interface{}, err error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	return nil, nil
}
