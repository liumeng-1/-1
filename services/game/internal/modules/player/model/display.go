package model
import (
	 "server/services/game/internal/pb"
)
// Display 当前显示
type Display struct {
	
	Name           string   `bson:"name"`          // 角色名称
	NameColor      int32    `bson:"name_color"`    // 名字颜色
	Title          int32    `bson:"title"`         // 当前称谓
	TitleEffect    int32    `bson:"title_effect"`  // 称谓特效
	RoleModel      int32    `bson:"role_model"`    // 角色模型
	WeaponModel    int32    `bson:"weapon_model"`  // 武器模型
	FashionModel   int32    `bson:"fashion_model"` // 时装模型
	AuraModel      int32    `bson:"aura_model"`    // 光环模型
	FootprintModel int32    `bson:"foot_model"`    // 足迹模型
	ColorScheme    [3]int32 `bson:"color_scheme"`  // 染色数据
	MountModel     int32    `bson:"mount_model"`   // 坐骑模型
	
}

func NewDisplay(name string, title int32, roleModel int32) *Display {
	return &Display{
		Name:  name,
		Title: title,

		RoleModel:   roleModel,
		ColorScheme: [3]int32{0, 0, 0},
	}
}
func (d *Display) toProto() *pb.Display {
	return &pb.Display{
		Name:           d.Name,
		NameColor:      d.NameColor,
		Title:          d.Title,
		TitleEffect:    d.TitleEffect,
		RoleModel:      d.RoleModel,
		WeaponModel:    d.WeaponModel,
		FashionModel:   d.FashionModel,
		AuraModel:      d.AuraModel,
		FootprintModel: d.FootprintModel,
		ColorScheme:    d.ColorScheme[:],
		MountModel:     d.MountModel,
		
	}

}
