package conf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var defaultWatcher *FileWatcher[interface{}]

// YamlToJson 将YAML转换为JSON
func YamlToJson(data []byte) ([]byte, error) {
	var val interface{}
	if err := yaml.Unmarshal(data, &val); err != nil {
		return nil, err
	}
	return json.Marshal(toStringKeyMap(val))
}

// toStringKeyMap 将map[interface{}]interface{}转换为map[string]interface{}
func toStringKeyMap(val interface{}) interface{} {
	switch v := val.(type) {
	case map[interface{}]interface{}:
		ret := make(map[string]interface{})
		for k, v := range v {
			ret[fmt.Sprint(k)] = toStringKeyMap(v)
		}
		return ret
	case map[string]interface{}:
		ret := make(map[string]interface{})
		for k, v := range v {
			// 检查是否是 msg_range 字段
			if k == "msg_range" {
				// 处理 yaml 中的 [1000-5000] 格式
				if arr, ok := v.([]interface{}); ok && len(arr) == 1 {
					if rangeStr, ok := arr[0].(string); ok {
						parts := strings.Split(rangeStr, "-")
						if len(parts) == 2 {
							start, _ := strconv.ParseUint(parts[0], 10, 32)
							end, _ := strconv.ParseUint(parts[1], 10, 32)
							ret[k] = [2]uint32{uint32(start), uint32(end)}
							continue
						}
					}
				}
			}
			// 检查是否是时间字符串
			if str, ok := v.(string); ok {
				if duration, err := time.ParseDuration(str); err == nil {
					ret[k] = duration
					continue
				}
			}
			ret[k] = toStringKeyMap(v)
		}
		return ret
	case []interface{}:
		result := make([]interface{}, len(v))
		for i, item := range v {
			result[i] = toStringKeyMap(item)
		}
		return result
	case string, int, int64, float64, bool, nil:
		return v
	default:
		return fmt.Sprint(v)
	}
}

// Load 加载配置文件
func Load(filename string, v interface{}) error {
	// 读取文件
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Printf("读取配置文件失败: %v,加载默认配置\n", err)
		setDefaults(v)
		return nil
	}

	jsonBytes, err := YamlToJson(data)
	if err != nil {
		fmt.Printf("yaml转json失败: %v,加载默认配置\n", err)
		setDefaults(v)
		return nil
	}

	decoder := json.NewDecoder(bytes.NewReader(jsonBytes))
	decoder.UseNumber()

	if err := decoder.Decode(v); err != nil {
		if strings.Contains(err.Error(), "time.Duration") {
			var temp map[string]interface{}
			if err := json.Unmarshal(jsonBytes, &temp); err != nil {
				fmt.Printf("json解析失败: %v,加载默认配置\n", err)
				setDefaults(v)
				return nil
			}
			rv := reflect.ValueOf(v).Elem()
			if err := setDurationFields(rv, temp); err != nil {
				fmt.Printf("设置duration字段失败: %v,加载默认配置\n", err)
				setDefaults(v)
				return nil
			}
			return nil
		}
		fmt.Printf("json解析失败: %v,加载默认配置\n", err)
		setDefaults(v)
		return nil
	}

	setDefaultsIfEmpty(v)
	return nil
}

// setDefaults 设置默认值
func setDefaults(v interface{}) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return
	}
	setDefaultsForValue(rv.Elem())
}

// setDefaultsForValue 为指定的 reflect.Value 设置默认值
func setDefaultsForValue(rv reflect.Value) {
	if rv.Kind() != reflect.Struct {
		return
	}

	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		field := rv.Field(i)
		if !field.CanSet() {
			continue
		}

		if field.Kind() == reflect.Struct {
			setDefaultsForValue(field)
			continue
		}

		tag := rt.Field(i).Tag.Get("default")
		if tag == "" {
			continue
		}

		setFieldValue(field, tag)
	}
}

// setDefaultsIfEmpty 如果字段为空则设置默认值
func setDefaultsIfEmpty(v interface{}) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return
	}
	setDefaultsIfEmptyForValue(rv.Elem())
}

// setDefaultsIfEmptyForValue 为空字段设置默认值
func setDefaultsIfEmptyForValue(rv reflect.Value) {
	if rv.Kind() != reflect.Struct {
		return
	}

	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		field := rv.Field(i)
		if !field.CanSet() {
			continue
		}

		if field.Kind() == reflect.Struct {
			setDefaultsIfEmptyForValue(field)
			continue
		}

		tag := rt.Field(i).Tag.Get("default")
		if tag == "" {
			continue
		}

		if isFieldEmpty(field) {
			setFieldValue(field, tag)
		}
	}
}

// isFieldEmpty 检查字段是否为空值
func isFieldEmpty(field reflect.Value) bool {
	switch field.Kind() {
	case reflect.String:
		return field.String() == ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return field.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return field.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return field.Float() == 0

	case reflect.Slice:
		return field.Len() == 0
	default:
		return false
	}
}

// setFieldValue 根据字段类型设置值
func setFieldValue(field reflect.Value, value string) {
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if field.Type() == reflect.TypeOf(time.Duration(0)) {
			if d, err := time.ParseDuration(value); err == nil {
				field.SetInt(int64(d))
			}
			return
		}
		if val, err := strconv.ParseInt(value, 10, 64); err == nil {
			field.SetInt(val)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if val, err := strconv.ParseUint(value, 10, 64); err == nil {
			field.SetUint(val)
		}
	case reflect.Float32, reflect.Float64:
		if val, err := strconv.ParseFloat(value, 64); err == nil {
			field.SetFloat(val)
		}
	case reflect.Bool:
		if val, err := strconv.ParseBool(value); err == nil {
			field.SetBool(val)
		}
	case reflect.Slice:
		var val []interface{}
		if json.Unmarshal([]byte(value), &val) == nil {
			sliceType := field.Type()
			elemType := sliceType.Elem()
			newSlice := reflect.MakeSlice(sliceType, len(val), len(val))

			for i, item := range val {
				elem := newSlice.Index(i)
				switch elemType.Kind() {
				case reflect.String:
					if str, ok := item.(string); ok {
						elem.SetString(str)
					}
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					if num, ok := item.(float64); ok {
						elem.SetInt(int64(num))
					}
				case reflect.Float32, reflect.Float64:
					if num, ok := item.(float64); ok {
						elem.SetFloat(num)
					}
				case reflect.Bool:
					if b, ok := item.(bool); ok {
						elem.SetBool(b)
					}
				}
			}
			field.Set(newSlice)
		}
	}
}

// setDurationFields 设置 time.Duration 类型的字段
func setDurationFields(rv reflect.Value, data map[string]interface{}) error {
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		fieldValue := rv.Field(i)

		if !fieldValue.CanSet() {
			continue
		}

		jsonTag := field.Tag.Get("json")
		if jsonTag == "" {
			jsonTag = field.Name
		}
		jsonTag = strings.Split(jsonTag, ",")[0]

		if fieldValue.Kind() == reflect.Struct {
			if nestedData, ok := data[jsonTag]; ok {
				if nestedMap, ok := nestedData.(map[string]interface{}); ok {
					if err := setDurationFields(fieldValue, nestedMap); err != nil {
						return err
					}
				}
			}
			continue
		}

		if fieldValue.Type() == reflect.TypeOf(time.Duration(0)) {
			if val, ok := data[jsonTag]; ok {
				if strVal, ok := val.(string); ok {
					if d, err := time.ParseDuration(strVal); err == nil {
						fieldValue.SetInt(int64(d))
					}
				}
			}
		}
	}
	return nil
}

// LoadAndWatch 加载配置并监听变化
func LoadAndWatch(filename string, v any) error {
	if defaultWatcher == nil {
		w, err := NewFileWatcher[any](Load)
		if err != nil {
			return fmt.Errorf("创建配置监听器失败: %w", err)
		}
		defaultWatcher = w
	}
	return defaultWatcher.LoadAndWatch(filename, v)
}

// FindConfigFile 递归向上查找配置文件的完整路径
func FindConfigFile(filename string) (string, error) {
	var searchedPaths []string

	// 1. 如果是绝对路径，检查文件是否存在
	if filepath.IsAbs(filename) {
		if _, err := os.Stat(filename); err == nil {
			return filename, nil
		}
		searchedPaths = append(searchedPaths, filename)
	}

	// 2. 检查运行目录（可执行文件所在目录）
	execPath, err := os.Executable()
	if err == nil {
		realPath, err := filepath.EvalSymlinks(execPath)
		if err == nil {
			execPath = realPath
		}
		execDir := filepath.Clean(filepath.Dir(execPath))
		path := filepath.Join(execDir, filename)
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
		searchedPaths = append(searchedPaths, path)
	}

	// 3. 从工作目录开始向上递归查找
	workDir, err := os.Getwd()
	if err == nil {
		workDir = filepath.Clean(workDir)
		dir := workDir
		for {
			path := filepath.Join(dir, filename)
			if _, err := os.Stat(path); err == nil {
				return path, nil
			}
			searchedPaths = append(searchedPaths, path)

			parent := filepath.Dir(dir)
			parent = filepath.Clean(parent)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	return "", fmt.Errorf("找不到文件: %s\n已尝试以下路径:\n%s",
		filename, strings.Join(searchedPaths, "\n"))
}

// FindDirectoryEntries 递归向上查找目录并返回目录项
func FindDirectoryEntries(dirname string) ([]os.DirEntry, string, error) {
	var searchedPaths []string

	// 辅助函数:检查目录并读取内容
	checkAndReadDir := func(path string) ([]os.DirEntry, string, error) {
		info, err := os.Stat(path)
		if err == nil && info.IsDir() {
			entries, err := os.ReadDir(path)
			if err == nil {
				return entries, path, nil
			}
		}
		return nil, "", err
	}

	// 1. 如果是绝对路径，检查目录是否存在
	if filepath.IsAbs(dirname) {
		if entries, path, err := checkAndReadDir(dirname); err == nil {
			return entries, path, nil
		}
		searchedPaths = append(searchedPaths, dirname)
	}

	// 2. 检查运行目录（可执行文件所在目录）
	execPath, err := os.Executable()
	if err == nil {
		realPath, err := filepath.EvalSymlinks(execPath)
		if err == nil {
			execPath = realPath
		}
		execDir := filepath.Clean(filepath.Dir(execPath))
		path := filepath.Join(execDir, dirname)
		if entries, foundPath, err := checkAndReadDir(path); err == nil {
			return entries, foundPath, nil
		}
		searchedPaths = append(searchedPaths, path)
	}

	// 3. 从工作目录开始向上递归查找
	workDir, err := os.Getwd()
	if err == nil {
		workDir = filepath.Clean(workDir)
		dir := workDir
		for {
			path := filepath.Join(dir, dirname)
			if entries, foundPath, err := checkAndReadDir(path); err == nil {
				return entries, foundPath, nil
			}
			searchedPaths = append(searchedPaths, path)

			parent := filepath.Dir(dir)
			parent = filepath.Clean(parent)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	return nil, "", fmt.Errorf("找不到目录: %s\n已尝试以下路径:\n%s",
		dirname, strings.Join(searchedPaths, "\n"))
}
