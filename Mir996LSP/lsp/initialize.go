package lsp

import (
	"context"

	"robslove.com/mir996/lsp/protocol"

	log "github.com/sirupsen/logrus"
)

func (l *LspServer) Initialize(ctx context.Context, vs protocol.InitializeParams) (protocol.InitializeResult, error) {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	log.Debug("Initialize ...")

	__folders = _initWorkspaceFolders(vs.WorkspaceFolders)

	__fileStructs = make(map[string]FileStruct)
	__fileCaches = make(map[string][]byte)

	filePaths := _scanWorkspaceFolders(__folders)
	_handleFiles(filePaths)

	// gopls@v0.10.0
	return protocol.InitializeResult{
		Capabilities: protocol.ServerCapabilities{
			// 代码镜头（CodeLens）能力
			CodeLensProvider: &protocol.CodeLensOptions{
				ResolveProvider: true,
			},
			// 自动补全触发字符
			CompletionProvider: protocol.CompletionOptions{
				TriggerCharacters: []string{".", "\"", "'", ":", "-", "@", "#"},
			},
			// 文档链接能力
			DocumentLinkProvider: protocol.DocumentLinkOptions{},
			// 文本文档同步方式
			TextDocumentSync: &protocol.TextDocumentSyncOptions{
				Change:    protocol.Incremental,
				OpenClose: true,
				Save: protocol.SaveOptions{
					IncludeText: false,
				},
			},
			// 跳转定义、悬停、文档符号、格式化能力
			DefinitionProvider:              true,
			HoverProvider:                   true,
			DocumentSymbolProvider:          true,
			DocumentFormattingProvider:      true,
			DocumentRangeFormattingProvider: true,
			// 签名帮助能力（显示函数参数类型）
			SignatureHelpProvider: protocol.SignatureHelpOptions{
				TriggerCharacters: []string{"(", ","},
			},
			// 工作区相关能力
			Workspace: protocol.Workspace6Gn{
				WorkspaceFolders: protocol.WorkspaceFolders5Gn{
					Supported:           true,
					ChangeNotifications: "workspace/didChangeWorkspaceFolders",
				},
			},
		},
		// 服务器信息
		ServerInfo: protocol.PServerInfoMsg_initialize{
			Name:    "mir996",
			Version: "0",
		},
	}, nil
}

func (l *LspServer) Initialized(ctx context.Context, initialParam protocol.InitializedParams) error {
	l.requestMutex.Lock()
	defer l.requestMutex.Unlock()

	log.Debug("Initialized ...")

	// Load .editorconfig for each workspace folder
	loadCount := 0
	for _, folder := range __folders {
		err := loadEditorConfigForWorkspace(folder)
		if err != nil {
			// Error already logged in loadEditorConfigForWorkspace
			// Continue loading other workspaces even if one fails
		} else {
			loadCount++
		}
	}

	log.Infof("[editorconfig] Loaded editorconfigs for %d workspace folders", loadCount)

	return nil
}
