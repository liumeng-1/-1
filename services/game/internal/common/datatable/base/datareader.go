//===================================================
//创建时间：2025-04-07 10:54:36
//备    注：此代码为工具生成 请勿手工修改
//===================================================

package base

import (
	"bytes"
	"encoding/binary"
)

// DataReader 数据读取器
type DataReader struct {
	reader *bytes.Reader
	Rows   int32 // 行数
	Cols   int32 // 列数
}

// NewDataReader 创建数据读取器
func NewDataReader(data []byte) *DataReader {
	r := &DataReader{
		reader: bytes.NewReader(data),
	}
	// 读取行数和列数
	r.Rows = r.ReadInt32()
	r.Cols = r.ReadInt32()

	return r
}

// ReadByte 读取一个字节
func (r *DataReader) ReadByte() (byte, error) {
	return r.reader.ReadByte()
}

// ReadUInt8 读取无符号8位整数
func (r *DataReader) ReadUInt8() uint8 {
	b, err := r.ReadByte()
	if err != nil {
		panic(err)
	}
	return b
}

// ReadInt8 读取有符号8位整数
func (r *DataReader) ReadInt8() int8 {
	b, err := r.ReadByte()
	if err != nil {
		panic(err)
	}
	return int8(b)
}

// ReadBool 读取布尔值
func (r *DataReader) ReadBool() bool {
	b, err := r.ReadByte()
	if err != nil {
		panic(err)
	}
	return b == 1
}

// ReadInt16 读取有符号16位整数
func (r *DataReader) ReadInt16() int16 {
	var value int16
	if err := binary.Read(r.reader, binary.LittleEndian, &value); err != nil {
		panic(err)
	}
	return value
}

// ReadUInt16 读取无符号16位整数
func (r *DataReader) ReadUInt16() uint16 {
	var value uint16
	if err := binary.Read(r.reader, binary.LittleEndian, &value); err != nil {
		panic(err)
	}
	return value
}

// ReadUShort 读取无符号短整数 (兼容别名)
func (r *DataReader) ReadUShort() uint16 {
	return r.ReadUInt16()
}

// ReadShort 读取有符号短整数 (兼容别名)
func (r *DataReader) ReadShort() int16 {
	return r.ReadInt16()
}

// ReadInt32 读取32位整数
func (r *DataReader) ReadInt32() int32 {
	var value int32
	if err := binary.Read(r.reader, binary.LittleEndian, &value); err != nil {
		panic(err)
	}
	return value
}

// ReadUInt32 读取无符号32位整数
func (r *DataReader) ReadUInt32() uint32 {
	var value uint32
	if err := binary.Read(r.reader, binary.LittleEndian, &value); err != nil {
		panic(err)
	}
	return value
}

// ReadInt64 读取64位整数
func (r *DataReader) ReadInt64() int64 {
	var value int64
	if err := binary.Read(r.reader, binary.LittleEndian, &value); err != nil {
		panic(err)
	}
	return value
}

// ReadUInt64 读取无符号64位整数
func (r *DataReader) ReadUInt64() uint64 {
	var value uint64
	if err := binary.Read(r.reader, binary.LittleEndian, &value); err != nil {
		panic(err)
	}
	return value
}

// ReadFloat32 读取32位浮点数
func (r *DataReader) ReadFloat32() float32 {
	var value float32
	if err := binary.Read(r.reader, binary.LittleEndian, &value); err != nil {
		panic(err)
	}
	return value
}

// ReadFloat64 读取64位浮点数
func (r *DataReader) ReadFloat64() float64 {
	var value float64
	if err := binary.Read(r.reader, binary.LittleEndian, &value); err != nil {
		panic(err)
	}
	return value
}

// ReadDouble 读取64位浮点数 (兼容别名)
func (r *DataReader) ReadDouble() float64 {
	return r.ReadFloat64()
}

// ReadString 读取字符串
func (r *DataReader) ReadString() string {
	length := r.ReadUInt16()
	if length == 0 {
		return ""
	}

	strBytes := make([]byte, length)
	if _, err := r.reader.Read(strBytes); err != nil {
		panic(err)
	}
	str := string(strBytes)
	return str
}

// ReadInterface 读取通用接口，默认作为字符串处理
func (r *DataReader) ReadInterface() interface{} {
	return r.ReadString()
}
