import * as vscode from 'vscode';
import * as path from 'path';
import * as net from "net";
import { LanguageClient, LanguageClientOptions, StreamInfo, ServerOptions } from 'vscode-languageclient/node';

let client: LanguageClient | undefined;

var varType: vscode.TextEditorDecorationType;

export function lspClient(context: vscode.ExtensionContext): LanguageClient | undefined {
    startServer(context);
    return client;
}

async function startServer(context: vscode.ExtensionContext) {
    doStartServer(context).then(() => {

    });
}

async function doStartServer(context: vscode.ExtensionContext) {
    // 开发时使用SocketRPCServer，发布时使用RPCServer
    const serverOptions: ServerOptions = _localRPCServerOptions(context);
    //const serverOptions: ServerOptions = _socketRPCServerOptions();

    const clientOptions: LanguageClientOptions = _clientOptions();

    client = new LanguageClient('Lua', 'lsp', serverOptions, clientOptions);
    await client.start();
}

function stopServer() {
    if (client) {
        client.stop();
    }
}

function _socketRPCServerOptions(): ServerOptions {
    return () => {
        const connectionInfo = {
            host: 'localhost',
            port: 6969
        };
        let socket = net.connect(connectionInfo);
        let result: StreamInfo = {
            writer: socket,
            reader: socket as NodeJS.ReadableStream
        };

        socket.on('close', () => {
            console.log('lsp client connect close!');
        });
        return Promise.resolve(result);
    };
}

function _localRPCServerOptions(context: vscode.ExtensionContext): ServerOptions {
    let command = context.asAbsolutePath(path.join('lsp', 'mir996.exe'));
    return {
        command: command,
    };
}

function _clientOptions(): LanguageClientOptions {
    //workspace/didChangeWorkspaceFolders
    var filesWatchers = new Array<vscode.FileSystemWatcher>();
    filesWatchers.push(vscode.workspace.createFileSystemWatcher("**/*.lua"));

    return {
        documentSelector: [{ language: 'lua' }],
        synchronize: {
            fileEvents: filesWatchers,
        },
        progressOnInitialization: true,
        markdown: {
            isTrusted: true,
            supportHtml: true,
        },
    };
}