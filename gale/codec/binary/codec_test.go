package binary

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// 创建测试消息
func createTestMessage(msgID uint32, data []byte) []byte {
	buf := bytes.NewBuffer(nil)

	// 写入头部
	binary.Write(buf, binary.LittleEndian, uint32(len(data))) // 长度
	binary.Write(buf, binary.LittleEndian, msgID)             // 消息ID
	binary.Write(buf, binary.LittleEndian, uint16(0))         // 标志位

	// 写入数据
	buf.Write(data)
	return buf.Bytes()
}

func TestCodec_PacketSplit(t *testing.T) {
	codec, err := New(
		true,                       // enableCompression
		true,                       // enableEncryption
		16*1024*1024,               // maxMessageSize
		1024,                       // compressionThreshold
		[]byte("1234567890123456"), // aesKey
		[]byte("1234567890123456"), // aesIv
	)
	assert.NoError(t, err)

	// 1. 创建两个消息
	msg1 := createTestMessage(1, []byte("message 1"))
	msg2 := createTestMessage(2, []byte("message 2"))

	t.Logf("msg1 长度: %d, 内容: %v", len(msg1), msg1)

	// 2. 写入第一个消息的一部分
	data1 := msg1[:4]
	t.Logf("data1 长度: %d, 内容: %v", len(data1), data1)
	decoded, err := codec.Decode(data1)

	// 验证部分消息的解码结果
	assert.Equal(t, io.ErrShortBuffer, err)
	assert.Nil(t, decoded)

	// 3. 使用完整消息进行解包
	t.Logf("完整消息长度: %d, 内容: %v", len(msg1), msg1)
	decoded, err = codec.Decode(msg1)
	assert.NoError(t, err)
	assert.NotNil(t, decoded)

	if err == nil && decoded != nil {
		t.Logf("解码结果: id=%d, flags=%d, data=%s",
			decoded.GetMsgID(),
			decoded.GetFlags(),
			string(decoded.GetData()))
	}

	assert.Equal(t, uint32(1), decoded.GetMsgID())
	assert.Equal(t, []byte("message 1"), decoded.GetData())

	// 4. 写入第二个消息
	decoded, err = codec.Decode(msg2)
	assert.NoError(t, err)
	assert.NotNil(t, decoded)

	assert.Equal(t, uint32(2), decoded.GetMsgID())
	assert.Equal(t, []byte("message 2"), decoded.GetData())
}

func TestCodec_Compression(t *testing.T) {
	codec, err := New(
		true,                       // enableCompression
		false,                      // enableEncryption
		1024*1024,                  // maxMessageSize
		10,                         // compressionThreshold
		[]byte("1234567890123456"), // aesKey
		[]byte("1234567890123456"), // aesIv
	)
	assert.NoError(t, err)

	// 创建一个可压缩的消息(重复内容)
	data := bytes.Repeat([]byte("abc"), 100)
	msg := &BinaryMessage{
		MsgID: 1,
		Data:  data,
	}

	// 编码
	encoded, err := codec.Encode(msg)
	assert.NoError(t, err)

	// 验证压缩标志位
	flags := binary.LittleEndian.Uint16(encoded[8:10])
	assert.Equal(t, uint16(0x1), flags&0x1, "压缩标志位未设置")

	// 验证数据长度小于原始数据
	msgLen := binary.LittleEndian.Uint32(encoded[0:4])
	assert.Less(t, msgLen, uint32(len(data)), "数据未被压缩")

	// 解码并验证解压后的数据
	message, err := codec.Decode(encoded)
	assert.NoError(t, err)
	assert.Equal(t, msg.GetMsgID(), message.GetMsgID())
	assert.Equal(t, data, message.GetData())
}

func TestCodec_Encryption(t *testing.T) {
	codec, err := New(
		false,                      // enableCompression
		true,                       // enableEncryption
		1024*1024,                  // maxMessageSize
		0,                          // compressionThreshold
		[]byte("1234567890123456"), // aesKey
		[]byte("1234567890123456"), // aesIv
	)
	assert.NoError(t, err)

	// 创建消息
	msg := &BinaryMessage{
		MsgID: 1,
		Data:  []byte("secret data"),
	}

	// 编码
	encoded, err := codec.Encode(msg)
	assert.NoError(t, err)

	// 验证加密标志位
	flags := binary.LittleEndian.Uint16(encoded[8:10])
	assert.Equal(t, uint16(0x2), flags&0x2, "加密标志位未设置")

	// 验证消息体被加密(通过判断原始数据不存在)
	payload := encoded[10:]
	assert.NotEqual(t, msg.Data, payload, "数据未被加密")

	// 解码
	message, err := codec.Decode(encoded)
	assert.NoError(t, err)
	assert.Equal(t, msg.GetMsgID(), message.GetMsgID())
	assert.Equal(t, msg.GetData(), message.GetData())
}

// 添加新的测试用例:组合压缩和加密
func TestCodec_CompressionAndEncryption(t *testing.T) {
	codec, err := New(
		true,                       // enableCompression
		true,                       // enableEncryption
		1024*1024,                  // maxMessageSize
		10,                         // compressionThreshold
		[]byte("1234567890123456"), // aesKey
		[]byte("1234567890123456"), // aesIv
	)
	assert.NoError(t, err)

	// 创建一个可压缩的加密消息
	data := bytes.Repeat([]byte("secret data"), 20)
	msg := &BinaryMessage{
		MsgID: 1,
		Data:  data,
	}

	// 编码
	encoded, err := codec.Encode(msg)
	assert.NoError(t, err)
	t.Logf("原始数据长度: %d, 编码后长度: %d", len(data), len(encoded))

	// 验证标志位(压缩和加密都应该启用)
	flags := binary.LittleEndian.Uint16(encoded[8:10])
	assert.Equal(t, uint16(0x3), flags&0x3, "压缩和加密标志位未正确设置")

	// 验证数据被处理
	payload := encoded[10:]
	assert.NotEqual(t, data, payload, "数据未被处理")
	assert.Less(t, len(payload), len(data), "数据未被压缩")

	// 解码
	message, err := codec.Decode(encoded)
	assert.NoError(t, err)
	assert.Equal(t, msg.GetMsgID(), message.GetMsgID())
	assert.Equal(t, data, message.GetData())
}

func TestCodec_Concurrent(t *testing.T) {
	codec, err := New(
		false,                      // enableCompression
		false,                      // enableEncryption
		1024*1024,                  // maxMessageSize
		0,                          // compressionThreshold
		[]byte("1234567890123456"), // aesKey
		[]byte("1234567890123456"), // aesIv
	)
	assert.NoError(t, err)

	// 并发数量
	concurrency := 100
	// 每个goroutine发送的消息数
	messagesPerGoroutine := 100

	var wg sync.WaitGroup
	wg.Add(concurrency)

	for i := 0; i < concurrency; i++ {
		go func(id uint32) {
			defer wg.Done()

			for j := 0; j < messagesPerGoroutine; j++ {
				// 创建消息
				msg := &BinaryMessage{
					MsgID: id,
					Data:  []byte(fmt.Sprintf("msg-%d-%d", id, j)),
				}

				// 编码
				encoded, err := codec.Encode(msg)
				assert.NoError(t, err)

				// 解码并验证
				message, err := codec.Decode(encoded)
				if assert.NoError(t, err) {
					assert.Equal(t, msg.GetMsgID(), message.GetMsgID())
					assert.Equal(t, msg.GetData(), message.GetData())
				}
			}
		}(uint32(i))
	}

	wg.Wait()
}

// BenchmarkCodec_1024BytesWithCompressAndEncrypt 测试1024字节消息的压缩加密性能
func BenchmarkCodec_1024BytesWithCompressAndEncrypt(b *testing.B) {
	// 创建编解码器,启用压缩和加密
	codec, err := New(
		true,                       // enableCompression
		true,                       // enableEncryption
		1024*1024,                  // maxMessageSize
		512,                        // compressionThreshold
		[]byte("1234567890123456"), // aesKey
		[]byte("1234567890123456"), // aesIv
	)
	if err != nil {
		b.Fatal(err)
	}

	// 准备1024字节的测试数据(使用可压缩的重复数据)
	data := bytes.Repeat([]byte("Hello, World! "), 64) // 64 * 16 = 1024字节

	msg := &BinaryMessage{
		MsgID: 1,
		Data:  data,
	}

	// 重置计时器
	b.ResetTimer()

	// 运行基准测试
	for i := 0; i < b.N; i++ {
		encoded, err := codec.Encode(msg)
		if err != nil {
			b.Fatal(err)
		}

		decodedData, err := codec.Decode(encoded)
		if err != nil {
			b.Fatal(err)
		}

		if !bytes.Equal(decodedData.GetData(), data) {
			b.Fatal("解码后的数据与原始数据不匹配")
		}
	}

	// 输出额外的统计信息
	b.ReportMetric(float64(len(data)), "原始大小(B)")

	// 编码一次获取压缩后的大小
	encoded, _ := codec.Encode(msg)
	b.ReportMetric(float64(len(encoded)), "压缩加密后大小(B)")

	// 计算压缩比
	compressionRatio := float64(len(encoded)) / float64(len(data)) * 100
	b.ReportMetric(compressionRatio, "压缩比(%)")
}

// TestCodecPerformanceWithStats 测试编解码性能并输出详细统计信息
func TestCodecPerformanceWithStats(t *testing.T) {
	// 创建编解码器,启用压缩和加密
	codec, err := New(
		true,                       // enableCompression
		true,                       // enableEncryption
		1024*1024,                  // maxMessageSize
		512,                        // compressionThreshold
		[]byte("1234567890123456"), // aesKey
		[]byte("1234567890123456"), // aesIv
	)
	if err != nil {
		t.Fatal(err)
	}

	// 测试参数
	messageSize := 1024 // 1KB
	messageCount := 1000000

	// 准备测试数据(使用可压缩的重复数据)
	data := bytes.Repeat([]byte("Hello, World! "), messageSize/16)
	msg := &BinaryMessage{
		MsgID: 1,
		Data:  data,
	}

	// 性能统计
	var (
		totalTime      time.Duration
		encodeTimeMax  time.Duration
		encodeTimeMin  time.Duration = time.Hour
		encodeTimeSum  time.Duration
		decodeTimeMax  time.Duration
		decodeTimeMin  time.Duration = time.Hour
		decodeTimeSum  time.Duration
		processedSize  int64
		compressedSize int64
	)

	// 运行测试
	startTime := time.Now()

	for i := 0; i < messageCount; i++ {
		// 编码计时
		encodeStart := time.Now()
		encoded, err := codec.Encode(msg)
		encodeDuration := time.Since(encodeStart)
		if err != nil {
			t.Fatal(err)
		}

		// 更新编码统计
		encodeTimeSum += encodeDuration
		if encodeDuration > encodeTimeMax {
			encodeTimeMax = encodeDuration
		}
		if encodeDuration < encodeTimeMin {
			encodeTimeMin = encodeDuration
		}

		// 写入连接

		processedSize += int64(len(data))
		compressedSize += int64(len(encoded))

		// 解码计时
		decodeStart := time.Now()
		_, err = codec.Decode(encoded)
		decodeDuration := time.Since(decodeStart)
		if err != nil {
			t.Fatal(err)
		}

		// 更新解码统计
		decodeTimeSum += decodeDuration
		if decodeDuration > decodeTimeMax {
			decodeTimeMax = decodeDuration
		}
		if decodeDuration < decodeTimeMin {
			decodeTimeMin = decodeDuration
		}

		// 释放消息对象

	}

	totalTime = time.Since(startTime)
	messagesPerSecond := float64(messageCount) / totalTime.Seconds()

	// 输出统计结果
	t.Logf("=== 编解码性能测试结果 ===")
	t.Logf("总耗时: %v", totalTime)
	t.Logf("消息处理量: %.0f 条/秒", messagesPerSecond)
	t.Logf("")
	t.Logf("编码性能(毫秒):")
	t.Logf("  - 平均时间: %.3f ms", float64(encodeTimeSum.Microseconds())/float64(messageCount)/1000)
	t.Logf("  - 最大时间: %.3f ms", float64(encodeTimeMax.Microseconds())/1000)
	t.Logf("  - 最小时间: %.3f ms", float64(encodeTimeMin.Microseconds())/1000)
	t.Logf("")
	t.Logf("解码性能(毫秒):")
	t.Logf("  - 平均时间: %.3f ms", float64(decodeTimeSum.Microseconds())/float64(messageCount)/1000)
	t.Logf("  - 最大时间: %.3f ms", float64(decodeTimeMax.Microseconds())/1000)
	t.Logf("  - 最小时间: %.3f ms", float64(decodeTimeMin.Microseconds())/1000)
	t.Logf("")
	t.Logf("数据大小分析:")
	t.Logf("  - 原始大小: %.2f KB", float64(processedSize)/1024)
	t.Logf("  - 处理后大小: %.2f KB", float64(compressedSize)/1024)
	t.Logf("  - 压缩比: %.2f%%", float64(compressedSize)/float64(processedSize)*100)
	t.Logf("==============================")
}

// TestEchoPerformance 测试Echo服务器性能(1KB数据)
func TestEchoPerformance(t *testing.T) {
	// 创建编解码器,启用压缩和加密
	codec, err := New(
		true,                       // enableCompression
		true,                       // enableEncryption
		1024*1024,                  // maxMessageSize
		0,                          // compressionThreshold
		[]byte("1234567890123456"), // aesKey
		[]byte("1234567890123456"), // aesIv
	)
	if err != nil {
		t.Fatal(err)
	}

	// 准备1KB测试数据
	data := bytes.Repeat([]byte("Hello, World! "), 64) // 64 * 16 = 1024字节
	msg := &BinaryMessage{
		MsgID: 1,
		Data:  data,
	}

	// 获取一条消息的实际大小
	encoded, err := codec.Encode(msg)
	if err != nil {
		t.Fatal(err)
	}
	actualMsgSize := len(encoded)
	t.Logf("单条消息大小统计:")
	t.Logf("  - 原始大小: %d 字节", len(data))
	t.Logf("  - 头部大小: %d 字节", HeaderSize)
	t.Logf("  - 编码后大小: %d 字节", actualMsgSize)
	t.Logf("  - 压缩率: %.2f%%", float64(actualMsgSize-HeaderSize)/float64(len(data))*100)

	// 测试参数
	messageCount := 50000000        // 500万条消息
	concurrency := runtime.NumCPU() // 并发数使用CPU核心数
	msgsPerGoroutine := messageCount / concurrency

	// 创建对象池
	encodedPool := sync.Pool{
		New: func() interface{} {
			return make([]byte, actualMsgSize)
		},
	}

	// 性能统计变量
	var (
		totalEncodingTime int64 // 编码总时间(纳秒)
		totalDecodingTime int64 // 解码总时间(纳秒)
		processedMsgs     int64 // 处理消息数
		totalBytes        int64 // 处理字节数
		errorCount        int64 // 错误计数
	)

	// 获取初始内存状态
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	startAlloc := memStats.TotalAlloc
	startNumGC := memStats.NumGC
	startPauseTotalNs := memStats.PauseTotalNs

	// 创建等待组
	var wg sync.WaitGroup
	wg.Add(concurrency)

	// 记录开始时间
	startTime := time.Now()

	// 启动并发测试
	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()

			for j := 0; j < msgsPerGoroutine; j++ {
				// 从对象池获取缓冲区
				buf := encodedPool.Get().([]byte)

				// 编码计时
				encodeStart := time.Now()
				encoded, err := codec.Encode(msg)
				encodingTime := time.Since(encodeStart).Nanoseconds()
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					encodedPool.Put(buf)
					continue
				}
				atomic.AddInt64(&totalEncodingTime, encodingTime)

				// 解码计时
				decodeStart := time.Now()
				decoded, err := codec.Decode(encoded)
				decodingTime := time.Since(decodeStart).Nanoseconds()
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					encodedPool.Put(buf)
					continue
				}
				atomic.AddInt64(&totalDecodingTime, decodingTime)

				// 更新统计
				atomic.AddInt64(&processedMsgs, 1)
				atomic.AddInt64(&totalBytes, int64(len(encoded)))
				// 验证解码结果
				if decoded.GetMsgID() != msg.GetMsgID() {
					atomic.AddInt64(&errorCount, 1)
				}

				// 归还缓冲区到对象池
				encodedPool.Put(buf)
			}
		}()
	}

	// 等待所有goroutine完成
	wg.Wait()
	duration := time.Since(startTime)

	// 获取最终内存状态
	runtime.ReadMemStats(&memStats)
	endAlloc := memStats.TotalAlloc
	endNumGC := memStats.NumGC
	endPauseTotalNs := memStats.PauseTotalNs

	// 计算性能指标
	actualMsgs := atomic.LoadInt64(&processedMsgs)
	actualBytes := atomic.LoadInt64(&totalBytes)
	avgEncodingTime := float64(atomic.LoadInt64(&totalEncodingTime)) / float64(actualMsgs) / 1000 // 微秒
	avgDecodingTime := float64(atomic.LoadInt64(&totalDecodingTime)) / float64(actualMsgs) / 1000 // 微秒

	messagesPerSecond := float64(actualMsgs) / duration.Seconds()
	bytesPerSecond := float64(actualBytes) / duration.Seconds()

	// 计算GC指标
	gcCount := endNumGC - startNumGC
	gcPauseTime := time.Duration(endPauseTotalNs - startPauseTotalNs)
	memoryAllocated := endAlloc - startAlloc

	// 输出详细统计结果
	t.Logf("\n=== Echo性能测试结果 ===")
	t.Logf("测试配置:")
	t.Logf("  - 消息数量: %d", messageCount)
	t.Logf("  - 并发数: %d", concurrency)
	t.Logf("  - 压缩: ")
	t.Logf("  - 加密: ")
	t.Logf("")
	t.Logf("处理统计:")
	t.Logf("  - 实际处理消息数: %d", actualMsgs)
	t.Logf("  - 错误消息数: %d", atomic.LoadInt64(&errorCount))
	t.Logf("  - 实际处理字节数: %.2f MB", float64(actualBytes)/1024/1024)
	t.Logf("  - 平均编码时间: %.3f 微秒", avgEncodingTime)
	t.Logf("  - 平均解码时间: %.3f 微秒", avgDecodingTime)
	t.Logf("")
	t.Logf("性能指标:")
	t.Logf("  - 总耗时: %v", duration)
	t.Logf("  - 消息吞吐量: %.2f 消息/秒", messagesPerSecond)
	t.Logf("  - 实际带宽: %.2f MB/s", bytesPerSecond/1024/1024)
	t.Logf("")
	t.Logf("内存统计:")
	t.Logf("  - 内存分配: %.2f MB", float64(memoryAllocated)/1024/1024)
	t.Logf("  - GC次数: %d", gcCount)
	t.Logf("  - GC暂停时间: %v", gcPauseTime)
	t.Logf("  - 每次GC平均暂停: %v", gcPauseTime/time.Duration(gcCount))
	t.Logf("==============================")

	// 验证测试结果
	if atomic.LoadInt64(&errorCount) > 0 {
		t.Errorf("测试过程中发生错误: %d 次", atomic.LoadInt64(&errorCount))
	}
}
