---场景管理器
global.sceneManager = {}

---获取地图数据
---```
---local mapData = global.sceneManager:GetMapData2DPtr()
---if mapData then
---     
---end
---```
---@return table|nil
function global.sceneManager:GetMapData2DPtr() end

---地图坐标转世界坐标
---* x X坐标
---* y Y坐标
---* isCenter 是否居中
---@param x number
---@param y number
---@param isCenter boolean|nil
---@return table
function global.sceneManager:MapPos2WorldPos(x, y, isCenter) end

---世界坐标转地图坐标
---* worldPos 世界坐标 {x, y}
---* 返回值: mapX 地图X坐标, mapY 地图Y坐标
---@param worldPos table
---@return number, number
function global.sceneManager:WorldPos2MapPos(worldPos)
    local MapGridWidth = global.MMO.MapGridWidth or 48
    local MapGridHeight = global.MMO.MapGridHeight or 32
    return math.floor(worldPos.x / MapGridWidth), math.floor(-worldPos.y / MapGridHeight)
end

---获取地图宽度(像素)
---@return number
function global.sceneManager:GetMapWidthInPixel() end

---获取地图高度(像素)
---@return number
function global.sceneManager:GetMapHeightInPixel() end

---跟随玩家
---* pos 玩家位置 {x, y}
---@param pos table
function global.sceneManager:followPlayer(pos) end

---是否可行走
---* mapX 地图X坐标
---* mapY 地图Y坐标
---* isDead HP为0时是否可行走
---@param mapX number
---@param mapY number
---@param isDead boolean
function global.sceneManager:MarkCanWalk(mapX, mapY, isDead) end

---检查是否可以开门
---* mapX 地图X坐标
---* mapY 地图Y坐标
---@param mapX number
---@param mapY number
---@return boolean
function global.sceneManager:canOpenDoor(mapX, mapY) end

---打开门
---* mapX 地图X坐标
---* mapY 地图Y坐标
---@param mapX number
---@param mapY number
function global.sceneManager:openDoor(mapX, mapY) end

---关闭门
---* mapX 地图X坐标
---* mapY 地图Y坐标
---@param mapX number
---@param mapY number
function global.sceneManager:closeDoor(mapX, mapY) end

---改变门状态
---* mapX 地图X坐标
---* mapY 地图Y坐标
---* isOpen 是否打开 true:打开 false:关闭
---@param mapX number
---@param mapY number
---@param isOpen boolean
function global.sceneManager:changeGateState(mapX, mapY, isOpen) end