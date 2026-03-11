import * as vscode from 'vscode';

export function initLanguageStatusBar(context: vscode.ExtensionContext) {
    const languageStatusBarItem = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Left, 100);
    languageStatusBarItem.command = 'MirTuring.toggleLanguage';
    languageStatusBarItem.tooltip = '切换语言 (Toggle Language)';
    context.subscriptions.push(languageStatusBarItem);

    function updateLanguageStatusBar() {
        const currentLang = vscode.env.language;
        if (currentLang.startsWith('zh')) {
            languageStatusBarItem.text = '$(globe) 中文';
        } else {
            languageStatusBarItem.text = '$(globe) English';
        }
        languageStatusBarItem.show();
    }

    const toggleLanguageCommand = vscode.commands.registerCommand('MirTuring.toggleLanguage', async () => {
        const currentLang = vscode.env.language;
        const isChinese = currentLang.startsWith('zh');

        const options = isChinese ? [
            {
                label: 'Switch to English',
                description: '切换到英文'
            },
            {
                label: '$(settings-gear) Open Display Language Settings',
                description: '打开显示语言设置'
            }
        ] : [
            {
                label: '切换到中文',
                description: 'Switch to Chinese'
            },
            {
                label: '$(settings-gear) 打开显示语言设置',
                description: 'Open Display Language Settings'
            }
        ];

        const selection = await vscode.window.showQuickPick(options, {
            placeHolder: isChinese ? '选择语言 / Select Language' : 'Select Language / 选择语言'
        });

        if (selection) {
            await vscode.commands.executeCommand('workbench.action.configureLocale');
        }
    });
    context.subscriptions.push(toggleLanguageCommand);

    updateLanguageStatusBar();
}
