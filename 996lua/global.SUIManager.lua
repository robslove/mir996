global.SUIManager = {}

---获取背包索引
---* makeindex 物品索引
---@param makeindex number
---@return number|nil
function global.SUIManager:GetITEMBOXIndexByMakeIndex(makeindex) end

---请求物品信息
---* itemid 物品ID
---@param itemid number
function global.SUIManager:RequestItemShowInfo(itemid) end

---请求取出物品
---* data
---```
--- local data =
--- {
---     index = index, -- 背包索引
---     npcid = npcid, -- NPCID
--- }
---```
---@param data table
function global.SUIManager:RequestITEMBOXPutout(data) end

---请求存入物品
---* data
---```
--- local data =
--- {
---     makeindex = makeindex, -- 物品索引
---     index = index, -- 背包索引
---     npcid = npcid, -- NPCID
--- }
---```
---@param data table
function global.SUIManager:RequestITEMBOXPutin(data) end