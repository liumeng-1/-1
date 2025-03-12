package cache

import (
	"encoding/json"
	"strconv"
	"unsafe"

	"github.com/vmihailenco/msgpack/v5"
)

// 键编码器接口
type KeyEncoder[K comparable] interface {
	Encode(key K) (string, error)
}

// 基本类型快速处理
type FastEncoder[K comparable] struct{}

func (e *FastEncoder[K]) Encode(key K) (string, error) {
	switch k := any(key).(type) {
	case int:
		return strconv.FormatInt(int64(k), 10), nil
	case int8:
		return strconv.FormatInt(int64(k), 10), nil
	case int16:
		return strconv.FormatInt(int64(k), 10), nil
	case int32:
		return strconv.FormatInt(int64(k), 10), nil
	case int64:
		return strconv.FormatInt(k, 10), nil
	case uint:
		return strconv.FormatUint(uint64(k), 10), nil
	case uint8:
		return strconv.FormatUint(uint64(k), 10), nil
	case uint16:
		return strconv.FormatUint(uint64(k), 10), nil
	case uint32:
		return strconv.FormatUint(uint64(k), 10), nil
	case uint64:
		return strconv.FormatUint(k, 10), nil
	case uintptr:
		return strconv.FormatUint(uint64(k), 10), nil
	case string:
		return k, nil
	case float32:
		return strconv.FormatFloat(float64(k), 'f', -1, 32), nil
	case float64:
		return strconv.FormatFloat(k, 'f', -1, 64), nil
	default:
		data, err := msgpack.Marshal(k)
		if err != nil {
			return "", err
		}
		return *(*string)(unsafe.Pointer(&data)), nil
	}
}

// 值序列化接口
type ValueSerializer[V any] interface {
	Serialize(value V) ([]byte, error)
	Deserialize(data []byte) (V, error)
}

// MsgPackSerializer msgpack序列化器实现
type FastSerializer[V any] struct {
}

// Serialize 序列化
func (s *FastSerializer[V]) Serialize(v V) ([]byte, error) {
	// 对于基本类型,直接转换
	switch val := any(v).(type) {
	case int:
		return []byte(strconv.FormatInt(int64(val), 10)), nil
	case string:
		return stringToBytes(val), nil
	case []byte:
		return val, nil
	default:
		// 对于结构体类型，直接使用 msgpack.Marshal
		// 这样更安全，虽然会有一些性能损失
		return msgpack.Marshal(v)
	}
}

// Deserialize 反序列化
func (s *FastSerializer[V]) Deserialize(data []byte) (V, error) {
	var v V
	switch any(v).(type) {
	case int:
		val, err := strconv.ParseInt(bytesToString(data), 10, 64)
		if err != nil {
			return v, err
		}
		return any(int(val)).(V), nil
	case string:
		return any(bytesToString(data)).(V), nil
	case []byte:
		return any(data).(V), nil
	default:
		// 对于结构体类型，直接使用 msgpack.Unmarshal
		return v, msgpack.Unmarshal(data, &v)
	}
}

// 优化字符串转换内存分配
func bytesToString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return unsafe.String(unsafe.SliceData(b), len(b))
}

func stringToBytes(s string) []byte {
	if len(s) == 0 {
		return nil
	}
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// JSONSerializer JSON序列化器实现
type JSONSerializer[V any] struct{}

// Serialize JSON序列化
func (s *JSONSerializer[V]) Serialize(v V) ([]byte, error) {
	return json.Marshal(v)
}

// Deserialize JSON反序列化
func (s *JSONSerializer[V]) Deserialize(data []byte) (V, error) {
	var v V
	err := json.Unmarshal(data, &v)
	return v, err
}

// NewSerializer 创建序列化器
func NewSerializer[V any](serializerType string) ValueSerializer[V] {
	switch serializerType {
	case "json":
		return &JSONSerializer[V]{}
	default:
		return &FastSerializer[V]{}
	}
}
