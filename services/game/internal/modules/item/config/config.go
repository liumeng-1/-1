package config

// Config 玩家系统配置
type Config struct {
	StorageConfig StorageConfig
	ItemConfig    ItemConfig
	BagConfig     BagConfig
}

// BagConfig 背包配置
type BagConfig struct {
	// 背包扩充次数
	MaxBagExpand int `json:"maxBagExpand" default:"10"`
}

// ItemConfig 物品配置
type ItemConfig struct {
	// 堆叠数量上限
	MaxStack uint32 `json:"maxStack" default:"99"`
}

// StorageConfig 仓库配置
type StorageConfig struct {
	// 最大仓库页数
	MaxStoragePages int32 `json:"maxStoragePages" default:"20"`
}
