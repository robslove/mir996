import * as vscode from 'vscode';
import * as path from 'path';
import * as fs from 'fs';
import WikiProvider from './wikiProvider';

export function loadWikiProviders(context: vscode.ExtensionContext) {
    const jsonPath = path.join(context.extensionPath, 'resources', 'wiki.json');
    if (fs.existsSync(jsonPath)) {
        const json = JSON.parse(fs.readFileSync(jsonPath, 'utf-8'));
        if (json.wiki1) {
            const disp1 = vscode.window.registerTreeDataProvider('wiki1', new WikiProvider(context, json.wiki1));
            context.subscriptions.push(disp1 as vscode.Disposable);
        }
        if (json.wiki2) {
            const disp2 = vscode.window.registerTreeDataProvider('wiki2', new WikiProvider(context, json.wiki2));
            context.subscriptions.push(disp2 as vscode.Disposable);
        }
    }
}
