package engine

import (
	"gale/codec"
	"gale/log"

	"sync"
	"time"

	"github.com/panjf2000/gnet/v2"
	"google.golang.org/protobuf/proto"
)

// IConnection Define connection interface
type Connection interface {
	gnet.Conn

	GetConnID() uint64
	SetProperty(key string, value any)
	GetProperty(key string) (any, bool)
	RemoveProperty(key string)
	GetPlayerID() (uint32, bool)
	SetPlayerID(playerID uint32)
	IsAuthenticated() bool

	UpdateActivity()
	IsAlive() bool
	SendMsg(msg codec.Message) error
	SendProtoMsg(msgID uint32, msg proto.Message) error
	SetHeartBeat(checker HeartbeatChecker)
	//设置认证状态
	SetAuthenticated()
	//关闭连接
	Close() error
}


// Connection TCP connection module
// Used to handle the read and write business of TCP connections, one Connection corresponds to one connection
// (用于处理Tcp连接的读写业务 一个连接对应一个Connection)
type connection struct {
	// 当前连接的socket TCP套接字
	gnet.Conn
	// (当前连接的ID 也可以称作为SessionID，ID全局唯一 ，服务端Connection使用
	// uint64 取值范围：0 ~ 18,446,744,073,709,551,615
	// 这个是理论支持的进程connID的最大数量)
	connID uint64

	// Connection properties
	// (连接属性)
	property map[string]any

	// Lock to protect the current property
	// (保护当前property的锁)
	mu sync.RWMutex

	// Last activity time
	// (最后一次活动时间)
	lastActivityTime time.Time
	authenticated    bool
	codec            codec.Codec
	hc               HeartbeatChecker
	playerID         uint32
}

// (创建一个Server服务端特性的连接的方法)
func NewConnection(connID uint64, conn gnet.Conn, codec codec.Codec) Connection {
	return &connection{
		Conn:          conn,
		connID:        connID,
		property:      make(map[string]any),
		codec:         codec,
		playerID:      0,
		authenticated: false,
	}
}

func (c *connection) GetConnID() uint64 { return c.connID }
func (c *connection) SetProperty(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.property[key] = value
}
func (c *connection) GetProperty(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if value, ok := c.property[key]; ok {
		return value, true
	}
	return nil, false
}
func (c *connection) RemoveProperty(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.property, key)
}

func (c *connection) UpdateActivity() { c.lastActivityTime = time.Now() }
func (c *connection) IsAuthenticated() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.authenticated
}

func (c *connection) SendMsg(msg codec.Message) error {
	msgData, err := c.codec.Encode(msg)
	if err != nil {
		return err
	}

	_, err = c.Write(msgData)
	return err
}

func (c *connection) SendProtoMsg(msgID uint32, msg proto.Message) error {
	msgData, err := proto.Marshal(msg)
	if err != nil {
		return err
	}
	codecMsg, err := c.codec.NewMessage(msgID, msgData)
	if err != nil {
		return err
	}
	log.Debugf("[%v]发送消息=>id=%v,内容=%v", c.connID,msgID, msg)
	if err := c.SendMsg(codecMsg); err != nil {
		return err
	}

	return nil
}
func (c *connection) SetHeartBeat(checker HeartbeatChecker) {
	c.hc = checker
}

func (c *connection) IsAlive() bool {
	if c.hc == nil {
		return false
	}

	// (检查连接最后一次活动时间，如果超过心跳间隔，则认为连接已经死亡)
	return time.Since(c.lastActivityTime) < c.hc.GetInterval()
}
func (c *connection) Close() error {
	if c.hc != nil {
		c.hc.Stop()
	}

	return c.Conn.Close()
}
func (c *connection) GetPlayerID() (uint32, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.playerID, c.playerID != 0
}
func (c *connection) SetPlayerID(playerID uint32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.playerID = playerID
}

// 设置认证状态
func (c *connection) SetAuthenticated() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.authenticated = true
}
