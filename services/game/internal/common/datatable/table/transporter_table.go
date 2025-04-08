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

// TransporterTable 数据表
type TransporterTable struct {
	base.DataTableBase[*entity.TransporterEntity]
}

var Transporter = func() *TransporterTable {
	t := &TransporterTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.TransporterEntity]()
	return t
}()

// TableName 获取表名
func (t *TransporterTable) TableName() string {
	return "Transporter"
}

// LoadList 加载数据列表
func (t *TransporterTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.TransporterEntity{}
		entity.ID = reader.ReadInt32()
		entity.MapID = reader.ReadInt32()
		entity.PosX = reader.ReadInt32()
		entity.PosY = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.TargetMapID = reader.ReadInt32()
		entity.TargetX = reader.ReadInt32()
		entity.TargetY = reader.ReadInt32()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *TransporterTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
