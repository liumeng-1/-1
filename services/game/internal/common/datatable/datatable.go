package datatable

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"server/services/game/internal/common/datatable/table"

	"gale/conf"
	"gale/log"
)

var (
	tableWatcher *conf.FileWatcher[interface{ LoadList([]byte) }]
)

// LoadTables 加载所有数据表
func LoadTables(path string) error {

	// 初始化监听器
	if tableWatcher == nil {
		w, err := conf.NewFileWatcher[interface{ LoadList([]byte) }](loadTable)
		if err != nil {
			return fmt.Errorf("创建数据表监听器失败: %w", err)
		}
		tableWatcher = w
	}

	// 加载所有数据表
	tables := []struct {
		name string
		t    interface{ LoadList([]byte) }
	}{
		{"Npc", table.Npc},
		{"Map", table.Map},
		{"Audio", table.Audio},
		{"Transporter", table.Transporter},
		{"UIForm", table.UIForm},
		{"Item", table.Item},
		{"Title", table.Title},
		{"Skill", table.Skill},
		{"SkillMaster", table.SkillMaster},
		{"SkillContains", table.SkillContains},
		{"SkillPet", table.SkillPet},
		{"Dans", table.Dans},
		{"Pet", table.Pet},
		{"Dialogue", table.Dialogue},
	}

	// 加载所有表
	for _, t := range tables {
		filePath := filepath.Join(path, fmt.Sprintf("%s.bytes", t.name))
		if err := tableWatcher.LoadAndWatch(filePath, t.t); err != nil {
			return fmt.Errorf("加载%s表失败: %w", t.name, err)
		}
	}

	return nil
}

// loadTable 加载单个数据表
func loadTable(filePath string, t interface{ LoadList([]byte) }) error {
	// 1. 先检查文件是否存在且可读
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("文件不存在或无法访问: %w", err)
	}

	// 2. 使用 os.Open 打开文件，读取后立即关闭
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	// 读取文件内容
	data := make([]byte, fileInfo.Size())
	_, err = file.Read(data)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	// 3. 检查数据有效性
	if len(data) < 8 {
		return fmt.Errorf("数据文件格式错误: 文件过小")
	}

	// 4. 尝试加载数据
	defer func() {
		if r := recover(); r != nil {
			log.Error(fmt.Sprintf("加载数据表: %v panic: %v", filePath, r))
		}
	}()

	t.LoadList(data)
	return nil
}

// DebugTable 修改为使用泛型
func DebugTable[T any](tableName string, table interface{ GetList() []T }) {
	rows := table.GetList()
	log.Debug(fmt.Sprintf("表格 %s: 共%d行", tableName, len(rows)))
	if len(rows) > 0 {
		b, _ := json.MarshalIndent(rows[0], "", "  ")
		log.Debug(fmt.Sprintf("第一行数据:\n%s", string(b)))

		if len(rows) > 1 {
			b, _ = json.MarshalIndent(rows[len(rows)-1], "", "  ")
			log.Debug(fmt.Sprintf("最后一行数据:\n%s", string(b)))
		}
	}
}
