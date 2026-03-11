import * as vscode from 'vscode';
const luaExtIds = ['sumneko.lua', 'Lua'];

export async function ensureLuaAndConfigure() {
    let luaExt = luaExtIds.map((id) => vscode.extensions.getExtension(id)).find(Boolean);
    if (!luaExt) {
        const selection = await vscode.window.showWarningMessage(
            'Mir996 需要安装 (sumneko.lua). 现在安装吗？',
            '安装',
            '取消'
        );
        if (selection !== '安装') {
            return;
        }
        try {
            await vscode.commands.executeCommand('workbench.extensions.installExtension', 'sumneko.lua');
        } catch (err) {
            vscode.window.showErrorMessage('安装 Lua 插件失败: ' + err);
            return;
        }
        luaExt = luaExtIds.map((id) => vscode.extensions.getExtension(id)).find(Boolean);
        if (!luaExt) {
            vscode.window.showErrorMessage('未检测到 Lua 插件，无法配置 Lua.workspace.library。');
            return;
        }
    }

    try {
        const config = vscode.workspace.getConfiguration('Lua');
        const current: any = config.get('workspace.library') || [];
        let libArr: string[] = [];
        if (Array.isArray(current)) {
            libArr = current.slice();
        } else if (current && typeof current === 'object') {
            libArr = Object.keys(current);
        }

        // Remove any entries under */996/* (both Windows and POSIX separators).
        const filtered = libArr.filter((entry) => !/[\\/]996[\\/]/i.test(String(entry)));
        if (filtered.length !== libArr.length) {
            await config.update('workspace.library', filtered, vscode.ConfigurationTarget.Global);
        }
        //vscode.window.showInformationMessage('Configured Lua.workspace.library with MirTuring 996 files.');
    } catch (err: any) {
        vscode.window.showErrorMessage('Failed to update Lua.workspace.library: ' + (err && err.message ? err.message : String(err)));
    }
}
