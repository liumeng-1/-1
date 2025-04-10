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

// NpcTable 数据表
type NpcTable struct {
	base.DataTableBase[*entity.NpcEntity]
}

var Npc = func() *NpcTable {
	t := &NpcTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.NpcEntity]()
	return t
}()

// TableName 获取表名
func (t *NpcTable) TableName() string {
	return "Npc"
}

// LoadList 加载数据列表
func (t *NpcTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.NpcEntity{}
		entity.ID = reader.ReadInt32()
		entity.Map = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.ModelID = reader.ReadInt32()
		entity.DialogueID = reader.ReadInt32()
		entity.PosX = reader.ReadInt32()
		entity.PosY = reader.ReadInt32()
		entity.Direction = reader.ReadInt32()
		entity.Title = reader.ReadString()
		entity.EventID = reader.ReadInt32()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *NpcTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
