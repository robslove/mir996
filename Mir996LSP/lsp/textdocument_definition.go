package lsp

import (
	"context"

	"robslove.com/mir996/lsp/protocol"
)

func (l *LspServer) TextDocumentDefine(ctx context.Context, vs protocol.TextDocumentPositionParams) (locList []protocol.Location, err error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	return
}
