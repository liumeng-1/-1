package engine

import (
	"fmt"
	"gale/log"
	"time"
)

type HeartbeatChecker interface {
	SetOnRemoteNotAlive(OnRemoteNotAlive)
	SetHeartbeatMsgFunc(HeartBeatMsgFunc)
	SetHeartbeatFunc(HeartBeatFunc)
	BindRouter(uint32, Router)
	BindRouterSlices(uint32, ...RouterHandler)
	Start()
	Stop()
	SendHeartBeatMsg() error
	BindConn(Connection)
	Clone() HeartbeatChecker
	MsgID() uint32
	Router() Router
	RouterSlices() []RouterHandler
	GetInterval() time.Duration
}

// User-defined method for handling heartbeat detection messages
// (用户自定义的心跳检测消息处理方法)
type HeartBeatMsgFunc func(Connection) []byte

// HeartBeatFunc User-defined heartbeat function
// (用户自定义心跳函数)
type HeartBeatFunc func(Connection) error

// OnRemoteNotAlive User-defined method for handling remote connections that are not alive
// 用户自定义的远程连接不存活时的处理方法
type OnRemoteNotAlive func(Connection)

type HeartBeatOption struct {
	MakeMsg          HeartBeatMsgFunc // User-defined method for handling heartbeat detection messages(用户自定义的心跳检测消息处理方法)
	OnRemoteNotAlive OnRemoteNotAlive // User-defined method for handling remote connections that are not alive(用户自定义的远程连接不存活时的处理方法)
	HeartBeatMsgID   uint32           // User-defined ID for heartbeat detection messages(用户自定义的心跳检测消息ID)
	Router           Router           // User-defined business processing route for heartbeat detection messages(用户自定义的心跳检测消息业务处理路由)
	RouterSlices     []RouterHandler  //新版本的路由处理函数的集合
	HeartBeatFunc    HeartBeatFunc    // User-defined heartbeat sending function(用户自定义心跳发送函数)
}

const (
	HeartBeatDefaultMsgID uint32 = 99999
)

type heartbeatChecker struct {
	interval         time.Duration    //  Heartbeat detection interval(心跳检测时间间隔)
	quitChan         chan bool        // Quit signal(退出信号)
	makeMsg          HeartBeatMsgFunc //User-defined heartbeat message processing method(用户自定义的心跳检测消息处理方法)
	onRemoteNotAlive OnRemoteNotAlive //  User-defined method for handling remote connections that are not alive (用户自定义的远程连接不存活时的处理方法)
	msgID            uint32           // Heartbeat message ID(心跳的消息ID)
	router           Router           // User-defined heartbeat message business processing router(用户自定义的心跳检测消息业务处理路由)
	routerSlices     []RouterHandler  //(用户自定义的心跳检测消息业务处理新路由)
	conn             Connection       // Bound connection(绑定的连接)

	beatFunc HeartBeatFunc // // User-defined heartbeat sending function(用户自定义心跳发送函数)
}

/*
Default callback routing business for receiving remote heartbeat messages
(收到remote心跳消息的默认回调路由业务)
*/
type HeatBeatDefaultRouter struct {
	BaseRouter
}

func (r *HeatBeatDefaultRouter) Handle(req Request) {
	log.Infof("收到心跳消息, MsgID = %+v, Data = %s",
		req.GetMsgID(), string(req.GetData()))
}

func HeatBeatDefaultHandle(req Request) {
	log.Infof("收到心跳消息, MsgID = %+v, Data = %s",
		req.GetMsgID(), string(req.GetData()))
}

func makeDefaultMsg(conn Connection) []byte {
	msg := fmt.Sprintf("heartbeat [%s->%s]", conn.LocalAddr(), conn.RemoteAddr())
	return []byte(msg)
}

func notAliveDefaultFunc(conn Connection) {
	log.Infof("远程连接 %s 不存活, 关闭连接", conn.RemoteAddr())
	conn.Close()
}

func NewHeartbeatChecker(interval time.Duration) HeartbeatChecker {
	heartbeat := &heartbeatChecker{
		interval: interval,
		quitChan: make(chan bool,1),

		// Use default heartbeat message generation function and remote connection not alive handling method
		// (均使用默认的心跳消息生成函数和远程连接不存活时的处理方法)
		makeMsg:          makeDefaultMsg,
		onRemoteNotAlive: notAliveDefaultFunc,
		msgID:            HeartBeatDefaultMsgID,
		router:           &HeatBeatDefaultRouter{},
		routerSlices:     []RouterHandler{HeatBeatDefaultHandle},
		beatFunc:         nil,
	}

	return heartbeat
}

func (h *heartbeatChecker) SetOnRemoteNotAlive(f OnRemoteNotAlive) {
	if f != nil {
		h.onRemoteNotAlive = f
	}
}

func (h *heartbeatChecker) SetHeartbeatMsgFunc(f HeartBeatMsgFunc) {
	if f != nil {
		h.makeMsg = f
	}
}

func (h *heartbeatChecker) SetHeartbeatFunc(beatFunc HeartBeatFunc) {
	if beatFunc != nil {
		h.beatFunc = beatFunc
	}
}

func (h *heartbeatChecker) BindRouter(msgID uint32, router Router) {
	if router != nil && msgID != HeartBeatDefaultMsgID {
		h.msgID = msgID
		h.router = router
	}
}

func (h *heartbeatChecker) BindRouterSlices(msgID uint32, handlers ...RouterHandler) {
	if len(handlers) > 0 && msgID != HeartBeatDefaultMsgID {
		h.msgID = msgID
		h.routerSlices = append(h.routerSlices, handlers...)
	}
}

func (h *heartbeatChecker) start() {
	ticker := time.NewTicker(h.interval)
	for {
		select {
		case <-ticker.C:
			h.check()
		case <-h.quitChan:
			ticker.Stop()
			
			return
		}
	}
}

func (h *heartbeatChecker) Start() {
	go h.start()
}

func (h *heartbeatChecker) Stop() {

	h.quitChan <- true
}

func (h *heartbeatChecker) SendHeartBeatMsg() error {

	msg := h.makeMsg(h.conn)
	
	_, err := h.conn.Write(msg)
	if err != nil {
		log.Errorf("发送心跳消息失败: %v, msgId=%+v msg=%+v", err, h.msgID, msg)
		return err
	}

	return nil
}

func (h *heartbeatChecker) check() (err error) {

	if h.conn == nil {
		return nil
	}

	if !h.conn.IsAlive() {
		h.onRemoteNotAlive(h.conn)
	} else {
		if h.beatFunc != nil {
			err = h.beatFunc(h.conn)
		} else {
			err = h.SendHeartBeatMsg()
		}
	}

	return err
}

func (h *heartbeatChecker) BindConn(conn Connection) {
	h.conn = conn
	conn.SetHeartBeat(h)
}

// Clone clones to a specified connection
// (克隆到一个指定的连接上)
func (h *heartbeatChecker) Clone() HeartbeatChecker {

	heartbeat := &heartbeatChecker{
		interval:         h.interval,
		quitChan:         make(chan bool,1),
		beatFunc:         h.beatFunc,
		makeMsg:          h.makeMsg,
		onRemoteNotAlive: h.onRemoteNotAlive,
		msgID:            h.msgID,
		router:           h.router,
		conn:             nil, // The bound connection needs to be reassigned
	}

	// deep copy routerSlices
	heartbeat.routerSlices = append(heartbeat.routerSlices, h.routerSlices...)

	return heartbeat
}

func (h *heartbeatChecker) MsgID() uint32 {
	return h.msgID
}

func (h *heartbeatChecker) GetInterval() time.Duration {
	return h.interval
}

func (h *heartbeatChecker) Router() Router {
	return h.router
}

func (h *heartbeatChecker) RouterSlices() []RouterHandler {
	return h.routerSlices
}
