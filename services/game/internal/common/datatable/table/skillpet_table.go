//===================================================
//创建时间：2025-04-09 05:17:20
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package table

import (
	"os"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/base"
)

// SkillPetTable 数据表
type SkillPetTable struct {
	base.DataTableBase[*entity.SkillPetEntity]
}

var SkillPet = func() *SkillPetTable {
	t := &SkillPetTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.SkillPetEntity]()
	return t
}()

// TableName 获取表名
func (t *SkillPetTable) TableName() string {
	return "SkillPet"
}

// LoadList 加载数据列表
func (t *SkillPetTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.SkillPetEntity{}
		entity.ID = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.Type = reader.ReadInt32()
		entity.Des = reader.ReadString()
		entity.Icon = reader.ReadString()
		entity.Des1 = reader.ReadString()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *SkillPetTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
