import * as vscode from 'vscode';
import FolderDecorationProvider from './folderDecorationProvider';
import { ensureChineseLanguagePack } from './ensureLanguagePack';
import { ensureLuaAndConfigure } from './luaSetup';
import { initLanguageStatusBar } from './languageStatus';
import { loadWikiProviders } from './wikiLoader';
import { lspClient } from './lspClient';
import { configureLuaEncoding } from './encodingConfig';
import { registerWebviewCommands } from './commands';

export function activate(context: vscode.ExtensionContext) {
	console.log('Congratulations, your extension "MirTuring" is now active!');

	ensureChineseLanguagePack().catch(err => console.error('Error ensuring Chinese language pack:', err));
	ensureLuaAndConfigure().catch(err => console.error('Error configuring Lua support:', err));

	// 自动配置 Lua 文件编码
	configureLuaEncoding().catch(err => console.error('Error configuring Lua encoding:', err));

	initLanguageStatusBar(context);

	const provider = new FolderDecorationProvider();
	context.subscriptions.push(vscode.window.registerFileDecorationProvider(provider));

    registerWebviewCommands(context);

	try {
		loadWikiProviders(context);
	} catch (err) {
		console.error('Failed to load wiki providers:', err);
	}

	try {
		lspClient(context);
	} catch (err) {
		console.error('Failed to start CodeFormatServer language client:', err);
	}
}

export async function deactivate() {

}
