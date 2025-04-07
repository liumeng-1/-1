//===================================================
//创建时间：2025-04-07 10:54:36
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package table

import (
	"os"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/base"
)

// PetTable 数据表
type PetTable struct {
	base.DataTableBase[*entity.PetEntity]
}

var Pet = func() *PetTable {
	t := &PetTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.PetEntity]()
	return t
}()

// TableName 获取表名
func (t *PetTable) TableName() string {
	return "Pet"
}

// LoadList 加载数据列表
func (t *PetTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.PetEntity{}
		entity.ID = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.FightingLevel = reader.ReadInt32()
		entity.Attack = reader.ReadInt32()
		entity.Defense = reader.ReadInt32()
		entity.Health = reader.ReadInt32()
		entity.Magic = reader.ReadInt32()
		entity.Speed = reader.ReadInt32()
		entity.Dodge = reader.ReadInt32()
		entity.GrowthRateMin = reader.ReadFloat32()
		entity.GrowthRateMax = reader.ReadFloat32()
		entity.ColorA = reader.ReadInt32()
		entity.ColorB = reader.ReadInt32()
		entity.Skills = reader.ReadString()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *PetTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
