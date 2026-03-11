package lsp

import (
	"sync"

	"github.com/yinfei8/jrpc2"
	"github.com/yinfei8/jrpc2/handler"
	"robslove.com/mir996/lsp/util"
)

type LspServer struct {
	requestMutex sync.Mutex
}

var server *jrpc2.Server

func CreateServer() *jrpc2.Server {
	_ = util.InitExeLuaFuncInfos()
	_ = util.InitExeLuaDefInfos()

	lspServer := &LspServer{}

	server = jrpc2.NewServer(handler.Map{
		"initialize":                          handler.New(lspServer.Initialize),
		"initialized":                         handler.New(lspServer.Initialized),
		"workspace/didChangeWorkspaceFolders": handler.New(lspServer.DidChangeWorkspaceFolders),
		"textDocument/formatting":             handler.New(lspServer.TextDocumentFormatting),
		"textDocument/documentSymbol":         handler.New(lspServer.TextDocumentSymbol),
		"textDocument/codeLens":               handler.New(lspServer.TextDocumentCodeLens),
		"textDocument/documentLink":           handler.New(lspServer.TextDocumentdocumentLink),
		"textDocument/definition":             handler.New(lspServer.TextDocumentDefine),
		"textDocument/completion":             handler.New(lspServer.TextDocumentComplete),
		"textDocument/didOpen":                handler.New(lspServer.TextDocumentDidOpen),
		"textDocument/didClose":               handler.New(lspServer.TextDocumentDidClose),
		"textDocument/didChange":              handler.New(lspServer.TextDocumentDidChange),
		"textDocument/hover":                  handler.New(lspServer.TextDocumentHover),
		"textDocument/signatureHelp":          handler.New(lspServer.TextDocumentSignatureHelp),
		"textDocument/inlayHint":              handler.New(lspServer.TextDocumentInlayHint),
	}, &jrpc2.ServerOptions{
		AllowPush:   true,
		Concurrency: 4,
		//Logger: LspLog,
	})

	return server
}
