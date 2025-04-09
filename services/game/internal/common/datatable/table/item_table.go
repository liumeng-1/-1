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

// ItemTable 数据表
type ItemTable struct {
	base.DataTableBase[*entity.ItemEntity]
}

var Item = func() *ItemTable {
	t := &ItemTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.ItemEntity]()
	return t
}()

// TableName 获取表名
func (t *ItemTable) TableName() string {
	return "Item"
}

// LoadList 加载数据列表
func (t *ItemTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.ItemEntity{}
		entity.ID = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.Icon = reader.ReadString()
		entity.MainType = reader.ReadInt32()
		entity.SubType = reader.ReadInt32()
		entity.Value = reader.ReadInt32()
		entity.Description = reader.ReadString()
		entity.IsAdd = reader.ReadBool()
		entity.Price = reader.ReadInt32()
		entity.Remark = reader.ReadString()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *ItemTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
