package model

import "time"

// Colors 染色数据
type Colors struct {
	A int32 `bson:"a"` // 染色A
	B int32 `bson:"b"` // 染色B
	C int32 `bson:"c"` // 染色C
}

// TitleInfo 称谓信息
type TitleInfo struct {
	ID         int32     `bson:"id"`          // 称谓ID
	CreateTime time.Time `bson:"create_time"` // 获得时间
}

// TitleEffect 称谓特效
type TitleEffect struct {
	ID         int32     `bson:"id"`          // 特效ID
	CreateTime time.Time `bson:"create_time"` // 获得时间
	ExpireTime time.Time `bson:"expire_time"` // 过期时间
}

// Display 当前显示
type Display struct {
	Name           string `bson:"name"`          // 角色名称
	NameColor      int32  `bson:"name_color"`    // 名字颜色
	Title          int32  `bson:"title"`         // 当前称谓
	TitleEffect    int32  `bson:"title_effect"`  // 称谓特效
	RoleModel      int32  `bson:"role_model"`    // 角色模型
	WeaponModel    int32  `bson:"weapon_model"`  // 武器模型
	FashionModel   int32  `bson:"fashion_model"` // 时装模型
	MountModel     int32  `bson:"mount_model"`   // 坐骑模型
	AuraModel      int32  `bson:"aura_model"`    // 光环模型
	FootprintModel int32  `bson:"foot_model"`    // 足迹模型
	Colors         Colors `bson:"colors"`        // 染色数据

	Titles  []TitleInfo   `bson:"titles"`  // 拥有的称谓列表
	Effects []TitleEffect `bson:"effects"` // 特效列表
}

func NewDisplay(name string, title int32, roleModel int32) *Display {
	return &Display{
		Name:      name,
		Title:     title,
		Titles:    []TitleInfo{{ID: title, CreateTime: time.Now()}},
		Effects:   []TitleEffect{},
		RoleModel: roleModel,
		Colors: Colors{
			A: 0,
			B: 0,
			C: 0,
		},
	}
}
