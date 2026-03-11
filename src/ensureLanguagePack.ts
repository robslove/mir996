import * as vscode from 'vscode';

export async function ensureChineseLanguagePack() {
    const zhLangExtId = 'ms-ceintl.vscode-language-pack-zh-hans';
    const zhLangExt = vscode.extensions.getExtension(zhLangExtId);
    if (!zhLangExt) {
        const selection = await vscode.window.showWarningMessage(
            'Mir996 建议安装 VSCode 中文语言包。现在安装吗？',
            '安装',
            '取消'
        );
        if (selection !== '安装') {
            return;
        }
        try {
            await vscode.commands.executeCommand('workbench.extensions.installExtension', zhLangExtId);
        } catch (err) {
            vscode.window.showErrorMessage('安装中文语言包失败: ' + err);
            return;
        }
    }
}
