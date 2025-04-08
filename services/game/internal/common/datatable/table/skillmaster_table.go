//===================================================
//创建时间：2025-04-08 07:55:33
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package table

import (
	"os"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/base"
)

// SkillMasterTable 数据表
type SkillMasterTable struct {
	base.DataTableBase[*entity.SkillMasterEntity]
}

var SkillMaster = func() *SkillMasterTable {
	t := &SkillMasterTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.SkillMasterEntity]()
	return t
}()

// TableName 获取表名
func (t *SkillMasterTable) TableName() string {
	return "SkillMaster"
}

// LoadList 加载数据列表
func (t *SkillMasterTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.SkillMasterEntity{}
		entity.ID = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.Des = reader.ReadString()
		entity.Icon = reader.ReadString()
		entity.SchoolId = reader.ReadUInt8()
		entity.School = reader.ReadString()
		entity.AttrType = reader.ReadUInt8()
		entity.Multiplier = reader.ReadFloat32()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *SkillMasterTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
