package lsp

import (
	"context"

	"robslove.com/mir996/lsp/protocol"
)

func (l *LspServer) TextDocumentCodeLens(ctx context.Context, params protocol.CodeLensParams) (lenses []protocol.CodeLens, err error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	return nil, nil

}
