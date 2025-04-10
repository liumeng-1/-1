package model

import "server/services/game/internal/pb"

//宠物
type Guardian struct {
	ID              uint32 `bson:"_id"`              // 对应玩家的id
	ModelID         int32  `bson:"model_id"`         // 模型ID
	Name            string `bson:"name"`             // 名称
	Level           int32  `bson:"level"`            // 等级
	MaxLevel        int32  `bson:"max_level"`        // 最大等级
	Endurance       int32  `bson:"endurance"`        // 耐力
	MaxEndurance    int32  `bson:"max_endurance"`    // 最大耐力
	Exp             int32  `bson:"exp"`              // 经验
	MaxExp          int32  `bson:"max_exp"`          // 最大经验
	Claimed         bool   `bson:"claimed"`          // 是否领取
	StorageCapacity int32  `bson:"storage_capacity"` // 仓库容量
	IsWatching      bool   `bson:"is_watching"`      //是否观看
}

func (g Guardian) ToProto() *pb.Guardian {
	return &pb.Guardian{
		ModelId:      g.ModelID,
		Name:         g.Name,
		Level:        g.Level,
		MaxLevel:     g.MaxLevel,
		Endurance:    g.Endurance,
		MaxEndurance: g.MaxEndurance,
		Exp:          g.Exp,
		MaxExp:       g.MaxExp,
	}
}
func NewGuardian(id uint32, modelID int32, name string) *Guardian {
	return &Guardian{
		ID:              id,
		ModelID:         modelID,
		Name:            name,
		Level:           1,
		MaxLevel:        175,
		Endurance:       5,
		MaxEndurance:    5,
		Exp:             1,
		MaxExp:          10,
		Claimed:         false,
		StorageCapacity: 3,
	}
}

// GetMaxPetCount 获取最大携带宠物数量
func (g *Guardian) GetMaxPetCount() int32 {
	return g.Level/25 + 3
}
