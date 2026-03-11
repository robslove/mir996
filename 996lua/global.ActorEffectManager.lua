---角色特效管理器
global.ActorEffectManager = {}

---添加角色特效
---* effect
---```
--- local effect =
--- {
---     actorID = actorID,  -- 角色ID
---     sfxID   = sfxID,    -- 特效ID
---     frame   = 0,        -- default 0
---     speed   = 1,        -- 播放速度
---     count   = 0,        -- 播放次数
---     front   = true,     -- 是否在前面
---     offsetX = offsetX,  -- X偏移
---     offsetY = offsetY,  -- Y偏移
--- }
---```
---@param effect table
function global.ActorEffectManager:AddEffect(effect) end

---删除角色特效
---* effect
---```
--- local effect =
--- {
---     actorID = actorID,  -- 角色ID
---     sfxID   = sfxID,    -- 特效ID
--- }
---```
---@param effect table
function global.ActorEffectManager:RmvEffect(effect) end

---检查角色特效是否失效
---@param effect table
---@return boolean
function global.ActorEffectManager:CheckInvalid(effect) end

---清理所有角色特效
function global.ActorEffectManager:Cleanup() end

---清理指定角色特效
---* actorID 角色ID
---@param actorID number
function global.ActorEffectManager:CleanupByActorID(actorID) end

---获取角色特效列表
---* actorID 角色ID
---@return table
---@param actorID number
function global.ActorEffectManager:GetItemsByActorID(actorID) end

---检查角色是否有特效
---* actorID 
---@return boolean
---@param actorID number
function global.ActorEffectManager:IsEmpty(actorID) end

---切换角色特效的可见性
---* actorID    角色ID
---* visible    true - 显示特效, false - 隐藏特效
---* actorID 
---@param visible boolean
---@param actorID number
function global.ActorEffectManager:RefreshActorEffectVisible(actorID, visible) end

---角色转向后跟随刷新特效方向
---* actor  角色对象
---* actorID    角色ID
---* actor 
---@param actorID number
---@param actor table
function global.ActorEffectManager:UpdateEffectDir(actor, actorID) end

---设置角色特效位置
---* actorID    角色ID
---* x          X坐标
---* y          Y坐标
---@param actorID number
---@param x number
---@param y number
function global.ActorEffectManager:setPosition(actorID, x, y) end