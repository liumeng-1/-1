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

// UIFormTable 数据表
type UIFormTable struct {
	base.DataTableBase[*entity.UIFormEntity]
}

var UIForm = func() *UIFormTable {
	t := &UIFormTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.UIFormEntity]()
	return t
}()

// TableName 获取表名
func (t *UIFormTable) TableName() string {
	return "UIForm"
}

// LoadList 加载数据列表
func (t *UIFormTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.UIFormEntity{}
		entity.ID = reader.ReadInt32()
		entity.Desc = reader.ReadString()
		entity.Name = reader.ReadString()
		entity.UIGroupId = reader.ReadUInt8()
		entity.DisableUILayer = reader.ReadBool()
		entity.IsLock = reader.ReadBool()
		entity.AssetPath = reader.ReadString()
		entity.CanMulit = reader.ReadBool()
		entity.ShowMode = reader.ReadInt32()
		entity.Effects = reader.ReadInt32()
		entity.IsMove = reader.ReadBool()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *UIFormTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
