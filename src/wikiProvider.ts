import * as vscode from 'vscode';
import * as path from 'path';

export type WikiEntryType = 'browser' | 'webview' | 'command' | 'markdown';

export interface WikiEntry {
    name: string;
    type?: WikiEntryType;
    url?: string;
    command?: string;
    commandArgs?: any[];
    iconPath?: string;
    items?: WikiEntry[];
}

export default class WikiProvider implements vscode.TreeDataProvider<WikiItem> {
    private _onDidChangeTreeData: vscode.EventEmitter<WikiItem | undefined | void> = new vscode.EventEmitter<WikiItem | undefined | void>();
    readonly onDidChangeTreeData: vscode.Event<WikiItem | undefined | void> = this._onDidChangeTreeData.event;

    constructor(private context: vscode.ExtensionContext, private data: WikiEntry[]) { }

    refresh(): void {
        this._onDidChangeTreeData.fire();
    }

    getTreeItem(element: WikiItem): vscode.TreeItem | Thenable<vscode.TreeItem> {
        return element;
    }

    getChildren(element?: WikiItem | undefined): vscode.ProviderResult<WikiItem[]> {
        if (!element) {
            return (this.data || []).map(e => this.toItem(e));
        }
        return (element.entry.items || []).map(e => this.toItem(e));
    }

    private toItem(entry: WikiEntry): WikiItem {
        const hasChildren = Array.isArray(entry.items) && entry.items.length > 0;
        const item = new WikiItem(entry.name, hasChildren ? vscode.TreeItemCollapsibleState.Collapsed : vscode.TreeItemCollapsibleState.None, entry);

        // set icon if provided (relative to extension resources)
        if (entry.iconPath) {
            const icon = this.context.asAbsolutePath(path.join('resources', entry.iconPath));
            item.iconPath = icon;
        }

        // For leaf nodes, handle different action types
        if (!hasChildren) {
            const type = entry.type || this.inferType(entry);

            switch (type) {
                case 'markdown':
                    if (entry.url && entry.url.startsWith('markdown://')) {
                        const rel = entry.url.replace('markdown://', '');
                        item.command = {
                            command: 'vscode.open',
                            title: 'Open Markdown',
                            arguments: [vscode.Uri.file(this.context.asAbsolutePath(rel))]
                        };
                    }
                    break;

                case 'browser':
                    if (entry.url) {
                        item.command = {
                            command: 'vscode.open',
                            title: 'Open URL',
                            arguments: [vscode.Uri.parse(entry.url)]
                        };
                    }
                    break;

                case 'webview':
                    if (entry.url) {
                        item.command = {
                            command: 'MirTuring.openWebview',
                            title: 'Open Webview',
                            arguments: [entry.url, entry.name]
                        };
                    }
                    break;

                case 'command':
                    if (entry.command) {
                        item.command = {
                            command: entry.command,
                            title: 'Execute Command',
                            arguments: entry.commandArgs
                        };
                    }
                    break;
            }
        }

        return item;
    }

    private inferType(entry: WikiEntry): WikiEntryType {
        if (entry.url?.startsWith('markdown://')) {
            return 'markdown';
        }
        if (entry.command) {
            return 'command';
        }
        return 'browser';
    }

}

class WikiItem extends vscode.TreeItem {
    constructor(public readonly label: string, public readonly collapsibleState: vscode.TreeItemCollapsibleState, public readonly entry: WikiEntry) {
        super(label, collapsibleState);
    }
}
