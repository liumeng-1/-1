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

// NameTable 数据表
type NameTable struct {
	base.DataTableBase[*entity.NameEntity]
}

var Name = func() *NameTable {
	t := &NameTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.NameEntity]()
	return t
}()

// TableName 获取表名
func (t *NameTable) TableName() string {
	return "Name"
}

// LoadList 加载数据列表
func (t *NameTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.NameEntity{}
		entity.ID = reader.ReadInt32()
		entity.Family = reader.ReadString()
		entity.Name = reader.ReadString()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *NameTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
