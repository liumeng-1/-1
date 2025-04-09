package config

type Config struct {
	Guardian GuardianCconfig `json:"guardian"`
	//最大等级
	MaxLevel int32 `json:"max_level"`
	//最大技能数量
	MaxSkillCount int32 `json:"max_skill_count"`
	//最大内丹数量
	MaxDanCount int32 `json:"max_dan_count"`
	//最大内丹等级
	MaxDanLevel int32 `json:"max_dan_level"`
	//升级经验
	LevelExpTable []int64 `json:"level_exp_table"`
	//神兽升级次数上限
	MaxGodUpgradeCount int32 `json:"max_god_upgrade_count"`
	//元宵使用上限
	MaxYuanXiaoCount int32 `json:"max_yuanxiao_count"`
	//炼兽真经使用上限
	MaxLianShouJingCount int32 `json:"max_lianshoujing_count"`
}
type GuardianCconfig struct {
	//初始宠物模型ID
	ModelID int32 `json:"model_id" default:"1176"`
	//初始宠物名称
	Name string `json:"name" default:"生肖狗"`
}

// calculateMaxExp 计算升级经验
func (c *Config) CalculateMaxExp(level int32) int64 {
	if level <= 0 || level > int32(len(c.LevelExpTable)) {
		return 0
	}
	return c.LevelExpTable[level]
}
