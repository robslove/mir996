---玩家管理器
global.playerManager = {}

---查找当前视野中的玩家ID列表
---* noMainPlayer 是否排除主玩家
---@return table, number
---@param noMainPlayer boolean|nil
function global.playerManager:FindPlayerIDInCurrViewField(noMainPlayer) end

---查找当前视野中的玩家对象列表
---* noMainPlayer 是否排除主玩家
---@return table, number
---@param noMainPlayer boolean|nil
function global.playerManager:FindPlayerInCurrViewField(noMainPlayer) end

---查找当前视野中的英雄对象列表
---@return table, number
function global.playerManager:FindHeroInCurrViewField() end

---根据ID查找当前视野中的玩家对象
---* playerID 玩家ID
---@param playerID number
---@return table|nil
function global.playerManager:FindOnePlayerInCurrViewFieldById(playerID) end

---获取当前视野中的玩家数量
---@return number
function global.playerManager:PlayerCountInView() end

---获取当前视野中的玩家对象列表
---@return table, number
function global.playerManager:GetPlayersInCurrViewField() end

---获取主玩家ID
---@return number
function global.playerManager:GetMainPlayerID() end