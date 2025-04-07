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

// SkillContainsTable 数据表
type SkillContainsTable struct {
	base.DataTableBase[*entity.SkillContainsEntity]
}

var SkillContains = func() *SkillContainsTable {
	t := &SkillContainsTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.SkillContainsEntity]()
	return t
}()

// TableName 获取表名
func (t *SkillContainsTable) TableName() string {
	return "SkillContains"
}

// LoadList 加载数据列表
func (t *SkillContainsTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.SkillContainsEntity{}
		entity.ID = reader.ReadInt32()
		entity.MasterId = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.Des = reader.ReadString()
		entity.Des1 = reader.ReadString()
		entity.Des2 = reader.ReadString()
		entity.Icon = reader.ReadString()
		entity.NeedFly = reader.ReadBool()
		entity.NeedHoly = reader.ReadBool()
		entity.LearnLevel = reader.ReadUInt32()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *SkillContainsTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
