package lsp

import (
	"context"

	"robslove.com/mir996/lsp/protocol"
)

func (l *LspServer) TextDocumentdocumentLink(ctx context.Context, vs protocol.DocumentLinkParams) (edit []protocol.DocumentLink, err error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	return
}
