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

// MapTable 数据表
type MapTable struct {
	base.DataTableBase[*entity.MapEntity]
}

var Map = func() *MapTable {
	t := &MapTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.MapEntity]()
	return t
}()

// TableName 获取表名
func (t *MapTable) TableName() string {
	return "Map"
}

// LoadList 加载数据列表
func (t *MapTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.MapEntity{}
		entity.ID = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.Width = reader.ReadInt32()
		entity.Height = reader.ReadInt32()
		entity.Type = reader.ReadInt32()
		entity.IsTeam = reader.ReadBool()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *MapTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
