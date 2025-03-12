package model

import (
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/table"
)

const (
	ItemTypeConsume     int32 = 1  // 消耗品
	ItemTypeMaterial    int32 = 2  // 材料
	ItemTypeNonTradable int32 = 3  // 不可交易
	ItemTypeEquipment   int32 = 10 // 装备
	ItemTypeOrnament    int32 = 11 // 饰品
	ItemTypeFashion     int32 = 12 // 锦衣
	ItemTypeTalisman    int32 = 13 // 法宝
	ItemTypePetEquip    int32 = 14 // 召唤兽装备
	ItemTypeMountEquip  int32 = 15 // 坐骑装备
	ItemTypeArtifact    int32 = 16 // 神器
	ItemTypeSpiritTool  int32 = 17 // 灵宝
)

const (
	ConsumableNormal      int32 = 1  // 普通消耗
	ConsumableMedicine    int32 = 2  // 药
	ConsumableCooking     int32 = 3  // 烹饪
	ConsumableFly         int32 = 4  // 飞行道具
	ConsumablePet         int32 = 5  // 对召唤使用
	ConsumableMount       int32 = 6  // 对坐骑使用
	ConsumableEquip       int32 = 7  // 对装备使用
	ConsumableGiftBag     int32 = 8  // 礼包
	ConsumableFurniture   int32 = 9  // 家具
	ConsumableFragment    int32 = 10 // 碎片
	ConsumablePetOrnament int32 = 11 // 召唤兽饰品
)

const (
	MaterialForge        int32 = 1 // 打造材料
	MaterialPetMix       int32 = 2 // 炼妖材料
	MaterialGem          int32 = 3 // 宝石
	MaterialRune         int32 = 4 // 符石
	MaterialFlower       int32 = 5 // 花
	MaterialMusic        int32 = 6 // 乐器
	MaterialHiddenWeapon int32 = 7 // 暗器
	MaterialChild        int32 = 8 // 孩子材料
	MaterialOther        int32 = 9 // 其他
)

const (
	NonTradeableBusinessGoods    int32 = 1 // 跑商商品
	NonTradeableEventMaterial    int32 = 2 // 活动材料
	NonTradeableQuestMaterial    int32 = 3 // 任务材料
	NonTradeableTalismanMaterial int32 = 4 // 法宝材料
	NonTradeableDungeonMaterial  int32 = 5 // 副本材料
	NonTradeableStoryMaterial    int32 = 6 // 剧情材料
)

const (
	EquipmentHead     int32 = 1 // 头部
	EquipmentNecklace int32 = 2 // 项链
	EquipmentWeapon   int32 = 3 // 武器
	EquipmentClothes  int32 = 4 // 衣服
	EquipmentBelt     int32 = 5 // 腰带
	EquipmentShoes    int32 = 6 // 鞋子
)

const (
	OrnamentBracelet int32 = 1 // 手镯
	OrnamentPendant  int32 = 2 // 佩饰
	OrnamentRing     int32 = 3 // 戒指
	OrnamentEarring  int32 = 4 // 耳饰
)

const (
	FashionClothes int32 = 1 // 衣服
	FashionWeapon  int32 = 2 // 武器
	FashionAura    int32 = 3 // 光环
	FashionTrail   int32 = 4 // 足迹
)

const (
	TalismanRecover int32 = 1 // 恢复
	TalismanAssist  int32 = 2 // 辅助
	TalismanDefense int32 = 3 // 防御
	TalismanAttack  int32 = 4 // 攻击
	TalismanCurse   int32 = 5 // 诅咒
)

// 召唤兽装备子类型
type PetEquipType int32

const (
	PetEquipWristband PetEquipType = 1 // 护腕
	PetEquipNecklace  PetEquipType = 2 // 项圈
	PetEquipArmor     PetEquipType = 3 // 铠甲
)

// 坐骑装备子类型
type MountEquipType int32

const (
	MountEquipHorse  MountEquipType = 1 // 汗血宝马
	MountEquipCrane  MountEquipType = 2 // 闲云野鹤
	MountEquipWolf   MountEquipType = 3 // 披甲战狼
	MountEquipSheep  MountEquipType = 4 // 欢喜羊羊
	MountEquipDeer   MountEquipType = 5 // 云魅仙鹿
	MountEquipBeast  MountEquipType = 6 // 魔力斗兽
	MountEquipTurtle MountEquipType = 7 // 神气小龟
	MountEquipGourd  MountEquipType = 8 // 宝贝葫芦
)

// 装备特效
type EquipmentEffect int32

const (
	EffectGodBless   EquipmentEffect = iota + 1 //神佑	－	战斗时当HP为0时，20%的几率出现神佑复活效果；
	EffectTreasure                              //珍宝	－	出售给装备收购商，获得的金钱是正常价值的5倍；
	EffectHit                                   //必中	－	物理攻击命中率100%；
	EffectEscape                                //迷踪	－	逃跑成功率增加；
	EffectMagic                                 //愤怒	－	使用法宝特技所消耗的愤怒值为正常的80%；
	EffectLife                                  //神农	－	战斗中使用药品恢复HP、MP的效果增加10%；
	EffectSimple                                //简易	－	佩带装备的人物等级要求降低5级；
	EffectNoLimit                               //无级别限制	－	佩带时没有角色等级的限制；
	EffectNoWear                                //永不磨损	－	使用不会消耗装备的耐久度。
	EffectStrong                                //坚固	－	装备的耐久度消耗速度减半。（不与永不磨损同时出现。）
	EffectHunt                                  //狩猎	－	捕捉召唤兽宝宝时成功率提升20%。（仅在捕捉宝宝时有效。）
	EffectKill                                  //绝杀	－	普通物理攻击时有20%几率将当前气血小于攻击者等级×20的普通怪物直接击飞。（只对NPC起效，若为鬼魂生物则直接击倒。）
	EffectFocus                                 //专注	－	战斗中使用法术时有15%几率不消耗魔法，不与神农同时出现。
	EffectMask                                  //伪装	－	当别人对你使用火眼金睛时，有50%几率会失败。
	EffectRepair                                //易修理	－	该装备修理时提升10%成功率及成功率上限
	EffectAngry                                 //暴怒	－	因气血损失而增加愤怒时，会额外获得20%的愤怒。 不会与"愤怒"同时出现。
	EffectFine                                  //精致	－	有该特效的装备宝石镶嵌等级上限加一级。
	EffectRegenerate                            //再生	－	佩戴者每回合可以回复装备等级/3的气血。
)

// Attribute 属性
type Attribute struct {
	Type  string `bson:"type"`  // 属性类型
	Value int32  `bson:"value"` // 属性值
}

// 宝石信息
type GemInfo struct {
	Type  int32 `bson:"type"`  // 宝石类型
	Level int32 `bson:"level"` // 宝石等级
}

// 套装信息
type SuitInfo struct {
	Type    int32 `bson:"type"`     // 套装类型(1变身术2追加法术3附加状态)
	SkillID int32 `bson:"skill_id"` // 套装技能ID
}

// 熔炼信息
type RefineInfo struct {
	Count     int32     `bson:"count"`     // 熔炼次数
	Attribute Attribute `bson:"attribute"` // 熔炼属性
}

// 临时效果
type TempEffect struct {
	ExpireTime int64 `bson:"expire_time"` // 到期时间
	Type       int32 `bson:"type"`        // 加成类型
	Value      int32 `bson:"value"`       // 数值
}

// 符石信息
type RuneInfo struct {
	ItemID    int32     `bson:"item_id"`   // 符石物品ID
	ComboID   int32     `bson:"combo_id"`  // 组合ID
	Attribute Attribute `bson:"attribute"` // 加成属性
}

// 基础物品属性
type BaseItem struct {
	ID         uint32 `bson:"_id"`          // 物品ID
	ConfigID   int32  `bson:"config_id"`    // 物品配置ID
	Count      uint32 `bson:"count"`        // 数量
	BindRoleID uint32 `bson:"bind_role_id"` // 绑定角色ID(0表示不绑定)
	ExpireTime int64  `bson:"expire_time"`  // 到期时间(0表示永久)
	Locked     bool   `bson:"is_locked"`    // 是否锁定
}

// 装备组件
type EquipComponent struct {
	Level       int32        `bson:"level"`        // 等级
	BaseAttrs   []Attribute  `bson:"base_attrs"`   // 基础属性
	ThreeCircle []Attribute  `bson:"three_circle"` // 三围属性
	Gems        []GemInfo    `bson:"gems"`         // 宝石
	SpecialAttr Attribute    `bson:"special_attr"` // 特殊属性
	SkillID     int32        `bson:"skill_id"`     // 特技ID
	Effects     []string     `bson:"effects"`      // 特效列表
	Holes       int32        `bson:"holes"`        // 开孔数
	Refine      RefineInfo   `bson:"refine"`       // 熔炼信息
	Runes       []RuneInfo   `bson:"runes"`        // 符石信息
	Suit        SuitInfo     `bson:"suit"`         // 套装信息
	Element     int32        `bson:"element"`      // 五行
	Durability  int32        `bson:"durability"`   // 耐久度
	Maker       string       `bson:"maker"`        // 制造者
	IsReinforce bool         `bson:"is_reinforce"` // 是否强化打造
	IsIdentify  bool         `bson:"is_identify"`  // 是否鉴定
	TempEffects []TempEffect `bson:"temp_effects"` // 临时效果
}

// 饰品组件
type OrnamentComponent struct {
	Level        int32       `bson:"level"`          // 等级
	BaseAttrs    []Attribute `bson:"base_attrs"`     // 基础属性
	ExtraAttrs   []Attribute `bson:"extra_attrs"`    // 附加属性
	GemLevel     int32       `bson:"gem_level"`      // 宝石等级
	IsIdentify   bool        `bson:"is_identify"`    // 是否鉴定
	Durability   int32       `bson:"durability"`     // 耐久度
	Maker        string      `bson:"maker"`          // 制造者
	HasSuperEasy bool        `bson:"has_super_easy"` // 是否有超级简易
}

// 法宝组件
type TalismanComponent struct {
	Spirit     int32       `bson:"spirit"`      // 灵气值
	Layer      int32       `bson:"layer"`       // 修炼层数
	CurExp     int64       `bson:"cur_exp"`     // 当前经验
	MaxExp     int64       `bson:"max_exp"`     // 最大经验
	School     string      `bson:"school"`      // 门派限制
	NeedLevel  int32       `bson:"need_level"`  // 需要等级
	BaseAttrs  []Attribute `bson:"base_attrs"`  // 基础属性
	ExtraAttrs []Attribute `bson:"extra_attrs"` // 附加属性
	Effects    []string    `bson:"effects"`     // 特效列表
}

// 召唤兽装备组件
type PetEquipComponent struct {
	Level      int32       `bson:"level"`       // 等级
	BaseAttrs  []Attribute `bson:"base_attrs"`  // 基础属性(防御 速度 伤害)
	ExtraAttrs []Attribute `bson:"extra_attrs"` // 附加属性
	GemLevel   int32       `bson:"gem_level"`   // 宝石等级
	Maker      string      `bson:"maker"`       // 制造者
	Durability int32       `bson:"durability"`  // 耐久度
}

// 时装组件
type FashionComponent struct {
	Level      int32       `bson:"level"`       // 等级
	BaseAttrs  []Attribute `bson:"base_attrs"`  // 基础属性
	ExtraAttrs []Attribute `bson:"extra_attrs"` // 附加属性
	ExpireTime int64       `bson:"expire_time"` // 到期时间
	IsWearing  bool        `bson:"is_wearing"`  // 是否穿戴
}

// 坐骑装备组件
type MountEquipComponent struct {
	Level      int32       `bson:"level"`       // 等级
	BaseAttrs  []Attribute `bson:"base_attrs"`  // 基础属性
	ExtraAttrs []Attribute `bson:"extra_attrs"` // 附加属性
	GemLevel   int32       `bson:"gem_level"`   // 宝石等级
	Durability int32       `bson:"durability"`  // 耐久度
	Maker      string      `bson:"maker"`       // 制造者
}

// 物品结构
type Item struct {
	BaseItem `bson:",inline"`
	// 装备组件
	EquipComponent *EquipComponent `bson:"equip_component,omitempty"`
	// 饰品组件
	OrnamentComponent *OrnamentComponent `bson:"ornament_component,omitempty"`
	// 时装组件
	FashionComponent *FashionComponent `bson:"fashion_component,omitempty"`
	// 法宝组件
	TalismanComponent *TalismanComponent `bson:"talisman_component,omitempty"`
	// 坐骑装备组件
	MountEquipComponent *MountEquipComponent `bson:"mount_equip_component,omitempty"`
	// 宠物装备组件
	PetEquipComponent *PetEquipComponent `bson:"pet_equip_component,omitempty"`
}

type Component interface {
	EquipComponent | OrnamentComponent | TalismanComponent | PetEquipComponent | FashionComponent | MountEquipComponent
}

// 泛型方法：获取组件
func GetComponent[T Component](i *Item) *T {
	var zero T
	switch any(zero).(type) {
	case EquipComponent:
		return any(i.EquipComponent).(*T)
	case OrnamentComponent:
		return any(i.OrnamentComponent).(*T)
	case TalismanComponent:
		return any(i.TalismanComponent).(*T)
	case PetEquipComponent:
		return any(i.PetEquipComponent).(*T)
	case FashionComponent:
		return any(i.FashionComponent).(*T)
	case MountEquipComponent:
		return any(i.MountEquipComponent).(*T)
	default:
		return nil
	}
}

// GetItemConfig 获取物品配置
func (i *Item) GetItemConfig() *entity.ItemEntity {
	return table.Item.GetByID(i.ConfigID)
}

// 获取出售价格
func (i *Item) GetSellPrice() uint32 {
	itemConfig := i.GetItemConfig()
	if itemConfig == nil {
		return 0
	}
	return uint32(itemConfig.Price) * i.Count
}

// 检查两个物品是否可以堆叠
func (i *Item) CanStack(other *Item) bool {
	itemConfig := i.GetItemConfig()
	otherItemConfig := other.GetItemConfig()
	if itemConfig == nil || otherItemConfig == nil {
		return false
	}
	return itemConfig.IsAdd &&
		otherItemConfig.IsAdd &&
		i.ConfigID == other.ConfigID &&
		i.ExpireTime == 0 && other.ExpireTime == 0 &&
		i.BindRoleID == other.BindRoleID &&
		!i.Locked && !other.Locked
}
