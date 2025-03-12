//===================================================
//创建时间：2025-03-12 09:14:20
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package table

import (
	"os"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/base"
)

// TitleTable 数据表
type TitleTable struct {
	base.DataTableBase[*entity.TitleEntity]
}

var Title = func() *TitleTable {
	t := &TitleTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.TitleEntity]()
	return t
}()

// TableName 获取表名
func (t *TitleTable) TableName() string {
	return "Title"
}

// LoadList 加载数据列表
func (t *TitleTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.TitleEntity{}
		entity.ID = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.Desc = reader.ReadString()
		entity.Deletable = reader.ReadBool()
		entity.ValidTime = reader.ReadInt32()
		entity.AttrType = reader.ReadUInt8()
		entity.AttrValue = reader.ReadUInt32()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *TitleTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
