package lsp

import (
	"context"

	"robslove.com/mir996/lsp/protocol"
)

func (l *LspServer) TextDocumentSignatureHelp(ctx context.Context, vs protocol.SignatureHelpParams) (signatureHelp interface{}, err error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	return
}
