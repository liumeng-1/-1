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

// CombatModelTable 数据表
type CombatModelTable struct {
	base.DataTableBase[*entity.CombatModelEntity]
}

var CombatModel = func() *CombatModelTable {
	t := &CombatModelTable{}
	t.DataTableBase = *base.NewDataTableBase[*entity.CombatModelEntity]()
	return t
}()

// TableName 获取表名
func (t *CombatModelTable) TableName() string {
	return "CombatModel"
}

// LoadList 加载数据列表
func (t *CombatModelTable) LoadList(data []byte) {
	// 先清空旧数据
	t.Clear()
	reader := base.NewDataReader(data)

	for i := int32(0); i < reader.Rows; i++ {
		entity := &entity.CombatModelEntity{}
		entity.ID = reader.ReadInt32()
		entity.Name = reader.ReadString()
		entity.Attack = reader.ReadString()
		entity.Attack1 = reader.ReadString()
		entity.Death = reader.ReadString()
		entity.Defense = reader.ReadString()
		entity.Fight = reader.ReadString()
		entity.Magic = reader.ReadString()
		entity.Run = reader.ReadString()
		entity.Thrashing = reader.ReadString()

		t.AddEntity(entity)
	}
}

// LoadFromFile 从文件加载数据
func (t *CombatModelTable) LoadFromFile(dir string) error {
	fileName := dir + "/" + t.TableName() + ".bytes"
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}
	t.LoadList(data)
	return nil
}
