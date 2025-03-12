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

// AudioTable 数据表
type AudioTable struct {
	base.DataTableBase[*entity.AudioEntity]
}

var Audio = func() *AudioTable {
	t := &AudioTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.AudioEntity]()
	return t
}()

// TableName 获取表名
func (t *AudioTable) TableName() string {
	return "Audio"
}

// LoadList 加载数据列表
func (t *AudioTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.AudioEntity{}
		entity.ID = reader.ReadInt32()
		entity.Desc = reader.ReadString()
		entity.AssetPath = reader.ReadString()
		entity.Volume = reader.ReadFloat32()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *AudioTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
