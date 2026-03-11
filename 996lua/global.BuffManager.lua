---BUFF管理器
global.BuffManager = {}

---添加Buff
---* data Buff数据 {actorID, buffID, param, ol, isInit, replaceId}
---@param data table
---@return boolean
function global.BuffManager:AddBuff(data) end

---更新Buff
---* data Buff数据 {actorID, buffID, param, ol}
---@param data table
---@return boolean
function global.BuffManager:UpdateBuff(data) end

---移除Buff
---* data Buff数据 {actorID, buffID}
---@param data table
---@return boolean
function global.BuffManager:RmvBuff(data) end

---清理指定角色的Buff
---* actorID 角色ID
---@param actorID number
function global.BuffManager:CleanupByActorID(actorID) end

---清理所有Buff
function global.BuffManager:Cleanup() end

---根据UID获取Buff数据
---* uid 角色ID
---@param uid number
---@return table
function global.BuffManager:GetDataByUID(uid) end

---根据UID获取Buff数量
---* uid 角色ID
---@param uid number
---@return number
function global.BuffManager:GetCountByUID(uid) end

---获取指定角色的Buff列表
---* actorID 角色ID
---* isAddEmpty 是否添加空Buff
---@param actorID number
---@param isAddEmpty boolean|
---@return table
function global.BuffManager:GetItemsByActorID(actorID, isAddEmpty) end

---获取指定角色的指定Buff
---* actorID 角色ID
---* buffID BuffID
---@param actorID number
---@param buffID number
---@return table|nil
function global.BuffManager:GetItem(actorID, buffID) end

---检查角色是否有Buff
---* actorID 角色ID
---@param actorID number
---@return boolean
function global.BuffManager:IsEmpty(actorID) end

---更新Buff方向
---* actorID 角色ID
---@param actorID number
function global.BuffManager:UpdateBuffSfxDir(actorID) end

---设置Buff位置
---* actorID 角色ID
---* x X坐标
---* y Y坐标
---@param actorID number
---@param x number
---@param y number
function global.BuffManager:setPosition(actorID, x, y) end

---是否中毒
---* actorID 角色ID
---@param actorID number
---@return boolean
function global.BuffManager:IsPoisoning(actorID) end

---是否中红毒
---* actorID 角色ID
---@param actorID number
---@return boolean
function global.BuffManager:IsPoisoningRed(actorID) end

---是否中绿毒
---* actorID 角色ID
---@param actorID number
---@return boolean
function global.BuffManager:IsPoisoningGreen(actorID) end

---是否麻痹
---* actorID 角色ID
---@param actorID number
---@return boolean
function global.BuffManager:IsFreezed(actorID) end

---是否有护盾
---* actorID 角色ID
---@param actorID number
---@return boolean
function global.BuffManager:IsHaveShield(actorID) end

---是否有护盾
---* actorID 角色ID
---@param actorID number
---@return boolean
function global.BuffManager:IsHaveAngelShield(actorID) end

---是否有幽灵盾
---* actorID 角色ID
---@param actorID number
---@return boolean
function global.BuffManager:IsHaveGhostShield(actorID) end

---是否在变色Buff
---* actorID 角色ID
---@param actorID number
---@return boolean
function global.BuffManager:IsInColorBuff(actorID) end

