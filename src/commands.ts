import * as vscode from 'vscode';
import { getColorsWebviewContent, getWebviewContent } from './webviewContent';

export function registerWebviewCommands(context: vscode.ExtensionContext): void {
	const openWebviewCommand = vscode.commands.registerCommand('MirTuring.openWebview', (url: string, title: string) => {
		const panel = vscode.window.createWebviewPanel(
			'webview',
			title,
			vscode.ViewColumn.One,
			{
				enableScripts: true,
				retainContextWhenHidden: true
			}
		);
		panel.webview.html = getWebviewContent(url);
	});
	context.subscriptions.push(openWebviewCommand);

	const openColorsCommand = vscode.commands.registerCommand('MirTuring.openColorsPanel', () => {
		const panel = vscode.window.createWebviewPanel(
			'colorsPanel',
			'颜色编号',
			vscode.ViewColumn.One,
			{
				enableScripts: true,
				retainContextWhenHidden: true
			}
		);
		panel.webview.html = getColorsWebviewContent();
	});
	context.subscriptions.push(openColorsCommand);
}
