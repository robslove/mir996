---动画管理器
global.FrameAnimManager = {}

---检查是否支持ETC2压缩格式
---@return boolean
function global.FrameAnimManager:CheckETC2() end

---检查序列动画是否未使用
---* anim
---@param anim table
function global.FrameAnimManager:CheckSequAnimUnused(anim) end

---设置动画混合模式
---* anim 
---@param blendType number
---@param anim table
function global.FrameAnimManager:setBlendFunc(anim, blendType) end

---创建技能特效动画
---* skillID 技能ID
---* dir 方向
---* extCB 回调函数
---* immediate 是否立即播放
---@param skillID number
---@param extCB function|nil
---@param dir number|nil
---@return table
---@param immediate boolean|nil
function global.FrameAnimManager:CreateSkillEffAnim(skillID, dir, extCB, immediate) end

---创建SFX特效动画
---* sfxID 
---@param dir number|nil
---@param sfxID number
---* extCB 
---@param immediate boolean|nil
---@param extCB nil
---@return table
function global.FrameAnimManager:CreateSFXAnim(sfxID, dir, extCB, immediate) end

---移除序列动画
---* anim
---@param anim table
function global.FrameAnimManager:RemoveSequAnim(anim) end

---获取加载计数
---@return number
function global.FrameAnimManager:GetLoadingCount() end

---卸载过期动画数据
function global.FrameAnimManager:unloadExpiredAnimData() end

---卸载未使用的动画数据
---@return boolean
function global.FrameAnimManager:unloadUnusedAnimData() end

---按类型和ID卸载未使用的动画数据
---* sfxType 
---@param sfxID number
---@param sfxType number
---@return boolean
function global.FrameAnimManager:unloadUnusedAnimDataByTypeID(sfxType, sfxID) end

---卸载所有未使用的动画数据
function global.FrameAnimManager:unloadAllUnusedAnimData() end

---卸载动画数据描述
---* animDataDesc 
---@return boolean
---@param animDataDesc table
function global.FrameAnimManager:unloadAnimDataDesc(animDataDesc) end

---获取动画临时ID
---* animType 
---@param sex number
---@param animType number
---@return number
function global.FrameAnimManager:GetAnimTemporaryID(animType, sex) end

---获取动画配置
---* animID 
---@param animType number
---@param animID number
---@return table
function global.FrameAnimManager:GetAnimConfig(animID, animType) end

---获取动画总时长
---* animType 
---* sex 
---@param rawAnimID number|nil
---@param action number
---@param animType number
---@return number
---@param sex number|nil
function global.FrameAnimManager:GetAnimTotalDuration(rawAnimID, animType, action, sex) end

---检查动画是否已加载
---* animType 
---* sex 
---@param rawAnimID number
---@param animType number
---@return boolean
---@param sex number
function global.FrameAnimManager:IsLoaded(animType, rawAnimID, sex) end

---检查动画是否被引用
---* animType 
---* sex 
---@param rawAnimID number
---@param animType number
---@return boolean
---@param sex number
function global.FrameAnimManager:IsReferenced(animType, rawAnimID, sex) end

---获取全局流逝时间()
---@return number
function global.FrameAnimManager:getGlobalElapsed() end

---获取空动画帧向量
---@return table
function global.FrameAnimManager:getAnimFrameVecEmpty() end