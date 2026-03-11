import * as vscode from 'vscode';
import * as path from 'path';

export type DescriptionMap = { [folderName: string]: string };

const defaultDescriptions: DescriptionMap = {
    // 脚本相关
    scripts: '脚本目录 (如: game_config 和 lua 脚本)',
    game_config: '游戏配置（LUA/JSON 等前端配置）',
    ssr: 'SSR / Lua 脚本相关',
    custom: '自定义脚本或扩展',
    item: '道具脚本/配置',
    player_show: '玩家展示/表演脚本',

    // 资源相关（UI / 图集 / 贴图 等）
    res: '资源目录 (UI / 贴图 / 图集 等)',
    private: '私有 UI 分包',
    official: '官方资源（游戏内默认资源）',
    public: '公共 UI 包（多人共享资源）',
    announce: '公告资源',
    bag_ui: '背包 UI 资源',
    chat: '聊天 UI 资源',
    damage_num: '伤害数字显示贴图',
    dark: '遮罩/暗色资源',
    loading: '加载页资源',
    login: '登录/选角界面资源',
    mail: '邮件 UI 资源',
    main: '主界面资源',
    minimap: '小地图资源',
    item_tips: '物品提示框资源',
    player_main: '玩家主界面资源',
    player_model: '玩家模型/资源',
    player_skill_layer: '玩家技能图层资源',
    skill: '技能相关资源',
    splash: '启动画面/闪屏资源',
    trade: '交易界面资源',
    skill_icon: '技能图标/图标集',

    // 动画/特效
    anim: '动画资源 (特效 / 怪物 / 玩家 等)',
    effect: '特效动画',
    hair: '发型动画/贴图',
    monster: '怪物动画/贴图',
    npc: 'NPC 相关动画/资源',
    player: '玩家动画/动作',
    weapon: '武器动画/效果',

    // 场景
    scene: '场景资源 (地图 / 对象 / 地块 等)',
    map: '地图资源',
    objects: '场景对象资源',
    smilies: '表情/小图标',
    tiles: '地块/瓦片资源',
    uimimap: '场景 UI/小地图贴图',

    // 数据配置
    data_config: '数据配置 (json/配置表 / 场景分割 等)',
    cuidata_json: 'CUIdata.json 或其他 JSON 配置',
    ModelAtlasSplitConfigs_txt: '模型/图集拆分配置 (ModelAtlasSplitConfigs.txt)',
    sceneAtlasSplitConfigs_txt: '场景图集拆分配置 (sceneAtlasSplitConfigs.txt)'
};

export class FolderDecorationProvider implements vscode.FileDecorationProvider {
    private descriptions: DescriptionMap;
    private _onDidChange = new vscode.EventEmitter<vscode.Uri | undefined>();
    public readonly onDidChange = this._onDidChange.event;

    constructor(descriptions?: DescriptionMap) {
        this.descriptions = Object.assign({}, defaultDescriptions, descriptions || {});
    }

    public updateDescriptions(descriptions: DescriptionMap) {
        this.descriptions = Object.assign({}, this.descriptions, descriptions);
        this._onDidChange.fire(undefined);
    }

    async provideFileDecoration(uri: vscode.Uri): Promise<vscode.FileDecoration | null> {
        try {
            const fsPath = uri.fsPath;
            if (!/\\DEV(\\|$)|\/DEV(\/|$)/i.test(fsPath)) {
                return null;
            }
            const name = path.basename(fsPath);
            const desc = this.descriptions[name];
            if (desc) {
                // return new vscode.FileDecoration(undefined, desc, new vscode.ThemeColor('charts.blue'));
                return new vscode.FileDecoration(undefined, desc);
            }
        } catch (e) {
            // swallow errors
        }
        return null;
    }
}

export default FolderDecorationProvider;
