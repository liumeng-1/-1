//===================================================
//创建时间：2025-04-08 07:55:32
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package base

import (
	"sync/atomic"
)

// Entity 实体接口
type Entity interface {
	GetID() int32
}

// 内部数据结构
type tableData[T Entity] struct {
	list []T
	dict map[int32]T
}

// DataTableBase 数据表基类
type DataTableBase[T Entity] struct {
	current atomic.Pointer[tableData[T]]
}

// NewDataTableBase 创建数据表基类
func NewDataTableBase[T Entity]() *DataTableBase[T] {
	dt := &DataTableBase[T]{}
	// 初始化空数据
	emptyData := &tableData[T]{
		list: make([]T, 0),
		dict: make(map[int32]T),
	}
	dt.current.Store(emptyData)
	return dt
}

// AddEntity 添加实体
func (t *DataTableBase[T]) AddEntity(entity T) {
	// 创建新的数据容器
	current := t.current.Load()
	newData := &tableData[T]{
		list: make([]T, 0, len(current.list)+1),
		dict: make(map[int32]T, len(current.dict)+1),
	}

	// 复制现有数据
	newData.list = append(newData.list, current.list...)
	for k, v := range current.dict {
		newData.dict[k] = v
	}

	// 添加新实体
	id := entity.GetID()
	newData.list = append(newData.list, entity)
	newData.dict[id] = entity

	// 原子切换
	t.current.Store(newData)
}

// GetByID 根据ID获取数据(无锁读取)
func (t *DataTableBase[T]) GetByID(id int32) T {
	current := t.current.Load()
	if current == nil {
		var zero T
		return zero
	}
	if entity, ok := current.dict[id]; ok {
		return entity
	}
	var zero T
	return zero
}

// GetList 获取所有数据(无锁读取)
func (t *DataTableBase[T]) GetList() []T {
	return t.current.Load().list
}

// Clear 清空数据
func (t *DataTableBase[T]) Clear() {
	newData := &tableData[T]{
		list: make([]T, 0),
		dict: make(map[int32]T),
	}
	t.current.Store(newData)
}
