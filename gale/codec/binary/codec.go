package binary

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"gale/codec"
	"io"

	"github.com/pierrec/lz4/v4"
	"google.golang.org/protobuf/proto"
)

var (
	ErrInvalidKeyLength   = errors.New("AES密钥长度必须为16字节")
	ErrInvalidIVLength    = errors.New("AES初始化向量长度必须为16字节")
	ErrInvalidDataLength  = errors.New("数据长度为0")
	ErrInvalidPadding     = errors.New("填充数据错误")
	ErrMessageTooLarge    = errors.New("消息长度超过最大限制")
	ErrInvalidData        = errors.New("原始数据长度为0")
	ErrInvalidCompression = errors.New("压缩数据长度无效")
)

const (
	FlagCompress = 1 << 0 // 压缩标志位
	FlagEncrypt  = 1 << 1 // 加密标志位
	HeaderSize   = 10     // 4(length) + 4(id) + 2(flags)
)

// BinaryCodec 二进制编解码器
type BinaryCodec struct {
	enableCompression    bool
	enableEncryption     bool
	maxMessageSize       uint32
	compressionThreshold int
	aesKey               []byte
	aesIv                []byte
}

// New 创建二进制编解码器
func New(enableCompression bool, enableEncryption bool, maxMessageSize uint32,
	compressionThreshold int, aesKey []byte, aesIv []byte) (codec.Codec, error) {

	if enableEncryption {
		if len(aesKey) != 16 {
			return nil, ErrInvalidKeyLength
		}
		if len(aesIv) != 16 {
			return nil, ErrInvalidIVLength
		}
	}

	return &BinaryCodec{
		enableCompression:    enableCompression,
		enableEncryption:     enableEncryption,
		maxMessageSize:       maxMessageSize,
		compressionThreshold: compressionThreshold,
		aesKey:               aesKey,
		aesIv:                aesIv,
	}, nil
}

func (c *BinaryCodec) NewMessage(data ...any) (codec.Message, error) {
	// 参数检查
	if len(data) < 2 {
		return nil, errors.New("binary protocol requires at least 2 parameters: msgID and data")
	}

	// 获取消息ID
	msgID, ok := data[0].(uint32)
	if !ok {
		return nil, errors.New("first parameter must be uint32 message ID")
	}

	// 处理消息数据
	var msgData []byte
	var err error

	switch v := data[1].(type) {
	case []byte:
		msgData = v
	case string:
		msgData = []byte(v)
	case proto.Message:
		msgData, err = proto.Marshal(v)
	default:
		msgData, err = json.Marshal(v)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to marshal message data: %w", err)
	}

	return &BinaryMessage{
		OriginalPackLen: len(msgData),
		MsgID:          msgID,
		Data:           msgData,
	}, nil
}

// 获取消息头长度
func (c *BinaryCodec) GetHeaderSize() int {
	return HeaderSize
}

// 优化后的processPayload
func (c *BinaryCodec) Decode(data []byte) (codec.Message, error) {
	if len(data) < HeaderSize {
		return nil, io.ErrShortBuffer
	}

	// 读取头部
	length := binary.LittleEndian.Uint32(data[0:4])
	id := binary.LittleEndian.Uint32(data[4:8])
	flags := binary.LittleEndian.Uint16(data[8:10])

	if length > c.maxMessageSize {
		return nil, ErrMessageTooLarge
	}

	if len(data) < int(length)+HeaderSize {
		return nil, io.ErrShortBuffer
	}

	data = data[HeaderSize : HeaderSize+length]
	needsCopy := true // 标记是否需要拷贝

	var (
		result []byte
		err    error
	)

	// 解密处理
	if flags&FlagEncrypt != 0 {
		if result, err = c.decrypt(data); err != nil {
			return nil, err
		}
		data = result
		needsCopy = false // 解密后的数据是新分配的,不需要拷贝
	}

	// 解压处理
	if flags&FlagCompress != 0 {
		if result, err = c.decompress(data); err != nil {
			return nil, err
		}
		data = result
		needsCopy = false // 解压后的数据是新分配的,不需要拷贝
	}

	// 只有原始数据(没有解压解密)才需要拷贝
	if needsCopy {
		final := make([]byte, len(data))
		copy(final, data)
		data = final
	}

	return &BinaryMessage{
		OriginalPackLen: int(length),
		MsgID:           id,
		Data:            data,
		Flags:           flags,
	}, nil
}

func (c *BinaryCodec) Encode(v codec.Message) ([]byte, error) {

	if uint32(len(v.GetData())) > c.maxMessageSize {
		return nil, fmt.Errorf("消息太大: %d > %d", len(v.GetData()), c.maxMessageSize)
	}

	flags := uint16(0)
	processedData := v.GetData()

	// 压缩数据
	if c.enableCompression && len(processedData) >= c.compressionThreshold {
		compressed, err := c.compress(processedData)
		if err != nil {
			return nil, fmt.Errorf("压缩数据失败: %w", err)
		}
		if len(compressed) < len(processedData) {
			processedData = compressed
			flags |= FlagCompress
		}
	}

	// 加密数据
	if c.enableEncryption {
		encrypted, err := c.encrypt(processedData)
		if err != nil {
			return nil, fmt.Errorf("加密数据失败: %w", err)
		}
		processedData = encrypted
		flags |= FlagEncrypt
	}

	totalSize := HeaderSize + len(processedData)
	buf := make([]byte, totalSize)
	binary.LittleEndian.PutUint32(buf[0:4], uint32(len(processedData)))
	binary.LittleEndian.PutUint32(buf[4:8], v.GetMsgID())
	binary.LittleEndian.PutUint16(buf[8:10], flags)
	copy(buf[10:], processedData)

	return buf, nil
}

// encrypt 加密数据
func (c *BinaryCodec) encrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(c.aesKey)
	if err != nil {
		return nil, fmt.Errorf("创建AES加密器失败: %w", err)
	}

	// 使用CBC模式
	mode := cipher.NewCBCEncrypter(block, c.aesIv)
	paddedData := pkcs7Padding(data, aes.BlockSize)
	encrypted := make([]byte, len(paddedData))
	mode.CryptBlocks(encrypted, paddedData)

	return encrypted, nil
}

// decrypt 解密数据
func (c *BinaryCodec) decrypt(data []byte) ([]byte, error) {
	block, err := aes.NewCipher(c.aesKey)
	if err != nil {
		return nil, fmt.Errorf("创建AES解密器失败: %w", err)
	}

	// 使用CBC模式
	mode := cipher.NewCBCDecrypter(block, c.aesIv)
	decrypted := make([]byte, len(data))
	mode.CryptBlocks(decrypted, data)

	// 去除填充
	return pkcs7UnPadding(decrypted)
}

// compress 压缩数据
func (c *BinaryCodec) compress(data []byte) ([]byte, error) {
	// 先写入原始长度，用于解压
	buf := make([]byte, 4+lz4.CompressBlockBound(len(data)))
	binary.LittleEndian.PutUint32(buf, uint32(len(data)))

	// 压缩数据
	n, err := lz4.CompressBlock(data, buf[4:], nil)
	if err != nil {
		return nil, fmt.Errorf("LZ4压缩失败: %w", err)
	}

	// 如果压缩后的大小比原始数据大，返回原始数据
	if n == 0 || n >= len(data) {
		result := make([]byte, 4+len(data))
		binary.LittleEndian.PutUint32(result, uint32(len(data)))
		copy(result[4:], data)
		return result, nil
	}

	return buf[:n+4], nil
}

// decompress 解压数据
func (c *BinaryCodec) decompress(data []byte) ([]byte, error) {
	if len(data) < 4 {
		return nil, ErrInvalidCompression
	}

	// 读取原始长度
	originalSize := binary.LittleEndian.Uint32(data[:4])
	if originalSize == 0 {
		return nil, ErrInvalidDataLength
	}

	// 创建解压缓冲区
	decompressed := make([]byte, originalSize)

	// 解压数据
	n, err := lz4.UncompressBlock(data[4:], decompressed)
	if err != nil {
		return nil, fmt.Errorf("LZ4解压失败: %w", err)
	}

	if uint32(n) != originalSize {
		return nil, fmt.Errorf("解压后大小不匹配: 期望 %d, 实际 %d", originalSize, n)
	}

	return decompressed, nil
}

// pkcs7UnPadding 去除填充
func pkcs7UnPadding(data []byte) ([]byte, error) {
	length := len(data)
	if length == 0 {
		return nil, ErrInvalidDataLength
	}

	unpadding := int(data[length-1])
	if unpadding > length {
		return nil, ErrInvalidPadding
	}

	return data[:(length - unpadding)], nil
}

// pkcs7Padding 填充数据
func pkcs7Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}
