//===================================================
//创建时间：2025-04-10 05:29:26
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package table

import (
	"os"
	"server/services/game/internal/common/datatable/entity"
	"server/services/game/internal/common/datatable/base"
)

// DialogueTable 数据表
type DialogueTable struct {
	base.DataTableBase[*entity.DialogueEntity]
}

var Dialogue = func() *DialogueTable {
	t := &DialogueTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.DialogueEntity]()
	return t
}()

// TableName 获取表名
func (t *DialogueTable) TableName() string {
	return "Dialogue"
}

// LoadList 加载数据列表
func (t *DialogueTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.DialogueEntity{}
		entity.ID = reader.ReadInt32()
		entity.IsNpc = reader.ReadBool()
		entity.Des = reader.ReadString()
		entity.DialogueText = reader.ReadString()
		entity.Next = reader.ReadInt32()
		entity.EventID = reader.ReadInt32()
		entity.Options = reader.ReadString()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *DialogueTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
