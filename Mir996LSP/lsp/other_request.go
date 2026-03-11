package lsp

import (
	"context"

	log "github.com/sirupsen/logrus"
	"robslove.com/mir996/lsp/protocol"
)

// 给客户端推送错误诊断消息
func (l *LspServer) publishDiagnostics(ctx context.Context, diagnostics protocol.PublishDiagnosticsParams) {
	err := server.Notify(ctx, "textDocument/publishDiagnostics", diagnostics)
	if err != nil {
		log.Debugf("PushShowMessage %v", err)
	}
}
