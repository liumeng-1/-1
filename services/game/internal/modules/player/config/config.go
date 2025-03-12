package config

// Config 玩家系统配置
type Config struct {
	//初始银子
	Silver uint64 `json:"silver" default:"100000"`
	//初始地图
	Map int32 `json:"map" default:"1003"`
	//初始坐标
	PosX int32 `json:"posX" default:"380"`
	PosY int32 `json:"posY" default:"480"`
	//初始等级
	Level uint32 `json:"level" default:"1"`
	//初始称谓
	Title int32 `json:"title" default:"1"`
	//初始储备
	Reserve uint64 `json:"reserve" default:"0"`
	//初始经验
	Exp uint64 `json:"exp" default:"0"`
	//升级经验
	LevelExpTable []uint64 `json:"levelExpTable"`
	//加入门派等级要求
	JoinLevelReq uint32 `json:"joinLevelReq" default:"10"`
	//最大等级
	MaxLevel uint32 `json:"maxLevel" default:"175"`
}
