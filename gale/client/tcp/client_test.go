package tcp

import (
	"context"
	"gale/client"
	"gale/codec/binary"
	"gale/conf"
	"gale/engine"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// 启动测试服务器
func startTestServer(t *testing.T) (*engine.GaleEngine, error) {
	// 创建服务器引擎配置
	cfg := &conf.Config{
		Auth: conf.AuthConfig{
			Enabled: false, // 关闭认证
		},
		Server: conf.ServerConfig{
			Host: "127.0.0.1",
			Port: 8888,
		},
		Protocol: conf.ProtocolConfig{
			EnableCompression: true,
			EnableEncryption:  true,
			MaxMessageSize:    8388608,
			AesKey:            "1234567890123456",
			AesIv:             "1234567890123456",
		},
		Log: conf.LogConfig{
			Level:  "info",
			Format: "console",
			Output: "stdout",
		},
	}

	// 创建服务器引擎
	eng, err := engine.NewGaleEngine(engine.WithConfig(cfg))
	assert.NoError(t, err, "创建服务器引擎失败")

	// 创建编解码器
	codec, err := binary.New(
		true,                       // 启用压缩
		true,                       // 启用加密
		8388608,                    // 最大消息大小
		1024,                       // 压缩阈值
		[]byte("1234567890123456"), // AES密钥
		[]byte("1234567890123456"), // AES IV
	)
	assert.NoError(t, err, "创建编解码器失败")

	// 注册测试路由
	eng.AddRouterSlices(1, func(request engine.Request) {
		// 获取请求数据
		msg := request.GetMessage()
		// 创建响应消息
		rspMsg, err := codec.NewMessage(msg.GetMsgID(), []byte("Server received: "+string(msg.GetData())))
		assert.NoError(t, err, "创建响应消息失败")
		// 编码响应消息
		rspData, err := codec.Encode(rspMsg)
		assert.NoError(t, err, "编码响应消息失败")
		// 发送响应
		conn := request.GetConnection()
		_, err = conn.Write(rspData)
		assert.NoError(t, err, "发送响应失败")
	})

	// 启动服务器
	go func() {
		err := eng.Start()
		assert.NoError(t, err, "启动服务器失败")
	}()

	// 等待服务器启动
	time.Sleep(time.Second)
	return eng, nil
}

func TestTcpClient(t *testing.T) {
	// 启动测试服务器
	eng, err := startTestServer(t)
	assert.NoError(t, err)
	defer func() {
		eng.Stop(context.Background())
		time.Sleep(time.Second) // 等待服务器关闭
	}()

	// 创建编解码器
	codec, err := binary.New(
		true,                       // 启用压缩
		true,                       // 启用加密
		8388608,                    // 最大消息大小
		1024,                       // 压缩阈值
		[]byte("1234567890123456"), // AES密钥
		[]byte("1234567890123456"), // AES IV
	)
	assert.NoError(t, err, "创建编解码器失败")

	// 创建配置
	config := &client.Config{
		Network:       "tcp",
		Address:       "127.0.0.1:8888", // 使用服务器配置的地址
		MultiCore:     true,
		Async:         true,
		NumClients:    1, // 先测试单个连接
		ReadTimeout:   5 * time.Second,
		WriteTimeout:  5 * time.Second,
		RetryInterval: time.Second,
		MaxRetries:    3,
	}

	// 创建客户端
	cli, err := New(config)
	assert.NoError(t, err, "创建客户端失败")
	defer cli.Close()

	// 连接服务器
	err = cli.Connect()
	assert.NoError(t, err, "连接服务器失败")

	// 等待连接建立
	time.Sleep(time.Second)

	// 获取所有连接
	conns := cli.GetConnections()
	assert.Equal(t, config.NumClients, len(conns), "连接数量不匹配")

	// 创建测试消息
	msg, err := codec.NewMessage(1, []byte("Hello Server!"))
	assert.NoError(t, err, "创建消息失败")
	data, err := codec.Encode(msg)
	assert.NoError(t, err, "编码消息失败")

	// 发送消息
	err = cli.Send(conns[0], data)
	assert.NoError(t, err, "发送消息失败")

	// 等待响应处理
	time.Sleep(time.Second)
}

func TestTcpClientConfig(t *testing.T) {
	// 启动测试服务器
	eng, err := startTestServer(t)
	assert.NoError(t, err)
	defer func() {
		eng.Stop(context.Background())
		time.Sleep(time.Second)
	}()

	tests := []struct {
		name    string
		config  *client.Config
		wantErr bool
	}{
		{
			name: "有效配置",
			config: &client.Config{
				Network:   "tcp",
				Address:   "127.0.0.1:8888",
				MultiCore: true,
			},
			wantErr: false,
		},
		{
			name:    "空配置",
			config:  nil,
			wantErr: false,
		},
		{
			name: "无效地址",
			config: &client.Config{
				Network: "tcp",
				Address: "256.256.256.256:99999",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cli, err := New(tt.config)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.NotNil(t, cli)

			if cli != nil {
				err = cli.Close()
				assert.NoError(t, err)
			}
		})
	}
}

func TestTcpClientRetry(t *testing.T) {
	config := &client.Config{
		Network:       "tcp",
		Address:       "127.0.0.1:9999", // 使用不存在的端口测试重试
		RetryInterval: 100 * time.Millisecond,
		MaxRetries:    2,
	}

	cli, err := New(config)
	assert.NoError(t, err)
	defer cli.Close()

	// 连接应该失败并重试
	err = cli.Connect()
	assert.Error(t, err)
}

func TestTcpClientMultiConnect(t *testing.T) {
	// 启动测试服务器
	eng, err := startTestServer(t)
	assert.NoError(t, err)
	defer func() {
		eng.Stop(context.Background())
		time.Sleep(time.Second)
	}()

	// 创建编解码器
	codec, err := binary.New(
		true,                       // 启用压缩
		true,                       // 启用加密
		8388608,                    // 最大消息大小
		1024,                       // 压缩阈值
		[]byte("1234567890123456"), // AES密钥
		[]byte("1234567890123456"), // AES IV
	)
	assert.NoError(t, err, "创建编解码器失败")

	config := &client.Config{
		Network:       "tcp",
		Address:       "127.0.0.1:8888",
		MultiCore:     true,
		NumClients:    3,
		RetryInterval: 100 * time.Millisecond,
		MaxRetries:    3,
	}

	cli, err := New(config)
	assert.NoError(t, err)
	defer cli.Close()

	err = cli.Connect()
	assert.NoError(t, err)

	time.Sleep(time.Second)

	// 验证连接数量
	conns := cli.GetConnections()
	assert.Equal(t, config.NumClients, len(conns))

	// 创建测试消息
	msg, err := codec.NewMessage(1, []byte("broadcast test"))
	assert.NoError(t, err, "创建消息失败")
	data, err := codec.Encode(msg)
	assert.NoError(t, err, "编码消息失败")

	// 测试广播
	err = cli.Broadcast(data)
	assert.NoError(t, err)

	time.Sleep(time.Second)
}
