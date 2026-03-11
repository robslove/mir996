import * as vscode from 'vscode';

/**
 * 自动配置 Lua 文件编码
 * 启用自动编码检测，支持 UTF-8 和 GB2312 自动识别
 */
export async function configureLuaEncoding() {
    const workspaceFolders = vscode.workspace.workspaceFolders;

    if (!workspaceFolders || workspaceFolders.length === 0) {
        console.log('No workspace folders found, skipping encoding configuration.');
        return;
    }

    console.log('Configuring Lua file encoding with auto-guess detection...');

    try {
        const config = vscode.workspace.getConfiguration();

        const updateIfAbsent = async <T>(key: string, value: T) => {
            const inspect = config.inspect<T>(key);
            if (inspect?.workspaceValue === undefined) {
                await config.update(key, value, vscode.ConfigurationTarget.Workspace);
                console.log(`Set ${key}`);
                return true;
            }

            console.log(`Skipped ${key}, already set in workspace`);
            return false;
        };

        const updateLanguageSettings = async (
            languageId: string,
            updates: Record<string, unknown>,
        ) => {
            const key = `[${languageId}]`;
            const inspect = config.inspect<Record<string, unknown>>(key);
            const workspaceValue = inspect?.workspaceValue;
            const current =
                workspaceValue && typeof workspaceValue === 'object' && !Array.isArray(workspaceValue)
                    ? workspaceValue
                    : {};
            const nextValue = {
                ...current,
                ...updates,
            };
            await config.update(key, nextValue, vscode.ConfigurationTarget.Workspace);
            console.log(`Set ${key}: ${Object.keys(updates).join(', ')}`);
        };

        const updateStringArraySetting = async (
            key: string,
            entries: string[],
        ) => {
            const inspect = config.inspect<string[]>(key);
            const workspaceValue = inspect?.workspaceValue;
            if (workspaceValue === undefined) {
                await config.update(key, entries, vscode.ConfigurationTarget.Workspace);
                console.log(`Set ${key}: ${entries.join(', ')}`);
                return;
            }

            if (!Array.isArray(workspaceValue)) {
                console.log(`Skipped ${key}, workspace value is not an array`);
                return;
            }

            const nextEntries = Array.from(new Set([...workspaceValue, ...entries]));
            if (nextEntries.length !== workspaceValue.length) {
                await config.update(key, nextEntries, vscode.ConfigurationTarget.Workspace);
                console.log(`Updated ${key} with ${entries.join(', ')}`);
                return;
            }

            console.log(`Skipped ${key}, already contains entries`);
        };

        // 清除旧的 files.encoding 配置（启用自动检测后不再需要固定编码）
        const encodingInspect = config.inspect<string>('files.encoding');
        if (encodingInspect?.workspaceValue !== undefined) {
            await config.update('files.encoding', undefined, vscode.ConfigurationTarget.Workspace);
            console.log('Cleared old files.encoding configuration');
        } else {
            console.log('Skipped clearing files.encoding, not set in workspace');
        }

        // 启用自动编码检测
        await updateIfAbsent('files.autoGuessEncoding', true);

        // 设置候选编码列表：UTF-8 和 GB2312
        await updateStringArraySetting('files.candidateGuessEncodings', ['utf8', 'gb2312']);

        //???
        // const hasEnvirDir = await workspaceHasEnvirDirectory(workspaceFolders);
        // if (hasEnvirDir) {
        //     await updateIfAbsent('Lua.runtime.fileEncoding', 'ansi', 'Lua.runtime.fileEncoding');
        // }
        
        // Lua 语言范围内：没有配置时才开启保存自动格式化
        const luaSettingsInspect = config.inspect<Record<string, unknown>>('[lua]');
        const luaWorkspaceValue = luaSettingsInspect?.workspaceValue;
        const hasLuaFormatOnSave =
            luaWorkspaceValue &&
            typeof luaWorkspaceValue === 'object' &&
            !Array.isArray(luaWorkspaceValue) &&
            'editor.formatOnSave' in luaWorkspaceValue;
        if (!hasLuaFormatOnSave) {
            await updateLanguageSettings(
                'lua',
                {
                    'editor.formatOnSave': true,
                },
            );
        } else {
            console.log('Skipped lua.editor.formatOnSave, already set in workspace');
        }

        // Lua 语言范围内：强制设置默认格式化器为本插件
        await updateLanguageSettings(
            'lua',
            {
                'editor.defaultFormatter': '996lua.mir996',
            },
        );

        await updatePerWorkspaceFolderSetting(
            workspaceFolders,
            'Lua.hint.enable',
            false,
        );

        await updatePerWorkspaceFolderSetting(
            workspaceFolders,
            'Lua.hover.enable',
            false,
            true,
        );

        await updatePerWorkspaceFolderSetting(
            workspaceFolders,
            'Lua.diagnostics.enable',
            false,
            true,
        );

        // vscode.window.showInformationMessage(
        //     'Mir996: 已启用 Lua 文件编码自动检测 (UTF-8 / GB2312)',
        // );
    } catch (err: any) {
        console.error('Failed to configure Lua encoding:', err);
        vscode.window.showErrorMessage(
            `Mir996: 配置 Lua 编码失败: ${err.message || String(err)}`,
        );
    }
}

async function updatePerWorkspaceFolderSetting<T>(
    workspaceFolders: readonly vscode.WorkspaceFolder[],
    key: string,
    value: T,
    overwriteExisting = false,
): Promise<void> {
    for (const folder of workspaceFolders) {
        const folderConfig = vscode.workspace.getConfiguration(undefined, folder.uri);
        const inspect = folderConfig.inspect<T>(key);
        const currentValue = inspect?.workspaceFolderValue;

        if (currentValue === undefined) {
            await folderConfig.update(key, value, vscode.ConfigurationTarget.WorkspaceFolder);
            console.log(`Set ${key} for ${folder.name}`);
            continue;
        }

        if (!overwriteExisting) {
            console.log(`Skipped ${key}, already set for ${folder.name}`);
            continue;
        }

        if (currentValue === value) {
            console.log(`Skipped ${key}, already ${String(value)} for ${folder.name}`);
            continue;
        }

        await folderConfig.update(key, value, vscode.ConfigurationTarget.WorkspaceFolder);
        console.log(`Overrode ${key} for ${folder.name}`);

    }
}

async function workspaceHasEnvirDirectory(
    workspaceFolders: readonly vscode.WorkspaceFolder[],
): Promise<boolean> {
    for (const folder of workspaceFolders) {
        if (folder.name.toLowerCase() === 'envir') {
            return true;
        }

        const matches = await vscode.workspace.findFiles(
            new vscode.RelativePattern(folder, '**/Envir/**'),
            '**/node_modules/**',
            1,
        );

        if (matches.length > 0) {
            return true;
        }
    }

    return false;
}
