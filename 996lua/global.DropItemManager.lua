---掉落物品管理器
global.DropItemManager = {}

---查找掉落物品
---* id 物品ID
---@param id number
---@return table|nil
function global.DropItemManager:FindDropItem(id) end

---查找当前视野中的掉落物品
---* range 搜索范围
---* sortNearToFarFromPlayer 是否按离玩家距离排序
---* ownerID 拥有者ID
---@param range number|nil
---@param sortNearToFarFromPlayer boolean|nil
---@param ownerID number|nil
---@return table, number
function global.DropItemManager:FindDropItemInCurrViewField(range, sortNearToFarFromPlayer, ownerID) end

---查找当前视野中的掉落物品ID列表
---* range 搜索范围
---* sortNearToFarFromPlayer 是否按离玩家距离排序
---* ownerID 拥有者ID
---@param range number|nil
---@param sortNearToFarFromPlayer boolean|nil
---@param ownerID number|nil
---@return table, number
function global.DropItemManager:FindDropIDInCurrViewField(range, sortNearToFarFromPlayer, ownerID) end

---查找当前视野中的所有掉落物品
---@return table, number
function global.DropItemManager:FindDropItemInCurrViewFieldAll() end

---查找指定地图坐标的所有掉落物品
---* X X坐标
---@param X number
---@param Y number
---@return table|nil
function global.DropItemManager:FindDropItemAllInMapXY(X, Y) end