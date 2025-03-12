package engine

import (
	"fmt"
	"gale/conf"
	"gale/log"

	"github.com/panjf2000/gnet/pkg/pool/goroutine"
)

// WorkerMode 工作模式
type WorkerMode string

// MsgHandler 消息处理器接口
type MsgHandler interface {
	// 添加消息处理路由
	AddRouter(msgID uint32, router Router)
	AddRouterSlices(msgId uint32, handler ...RouterHandler) RouterSlices
	Group(start, end uint32, Handlers ...RouterHandler) GroupRouterSlices
	Use(Handlers ...RouterHandler) RouterSlices

	Execute(request Request) // Execute interceptor methods on the responsibility chain(执行责任链上的拦截器方法)

	// (注册责任链任务入口，每个拦截器处理完后，数据都会传递至下一个拦截器，使得消息可以层层处理层层传递，顺序取决于注册顺序)
	AddInterceptor(interceptor Interceptor)

	// (SetHeadInterceptor 设置责任链的头拦截器，也就是第一个要执行的拦截器)
	// 默认情况下，责任链的头拦截器是msg decoder
	// this function will replace the head interceptor
	SetHeadInterceptor(interceptor Interceptor)
}

// msgHandler 消息处理器实现
type msgHandler struct {
	Apis         map[uint32]Router // 消息ID -> 路由处理器映射
	RouterSlices RouterSlices      // 路由切片处理器
	builder      *chainBuilder     // 责任链构造器
	workerPool   *goroutine.Pool   // 使用gnet的工作池
	config       *conf.Config    // 配置
}

// NewMsgHandler 创建消息处理器
func NewMsgHandler(pool *goroutine.Pool, cfg *conf.Config) MsgHandler {
	handle := &msgHandler{
		Apis:         make(map[uint32]Router),
		RouterSlices: NewRouterSlices(),
		builder:      newChainBuilder(),
		workerPool:   pool,
		config:       cfg,
	}

	// 将msgHandler添加到责任链尾部
	handle.builder.Tail(handle)
	return handle
}

// Execute 执行消息处理
func (mh *msgHandler) Execute(request Request) {

	mh.builder.Execute(request)

}

// Intercept 拦截器实现
func (mh *msgHandler) Intercept(chain Chain) IcResp {
	request := chain.Request()
	if request != nil {
		switch request.(type) {
		case Request:
			iRequest := request.(Request)
			// 使用gnet的工作池处理消息

			if !mh.config.Server.RouterSlicesMode {
				mh.doMsgHandler(iRequest)
			} else {
				mh.doMsgHandlerSlices(iRequest)
			}

		}
	}
	return chain.Proceed(chain.Request())
}

// SetHeadInterceptor 设置责任链头部拦截器
func (mh *msgHandler) SetHeadInterceptor(interceptor Interceptor) {
	if mh.builder != nil {
		mh.builder.Head(interceptor)
	}
}

// AddInterceptor 添加拦截器
func (mh *msgHandler) AddInterceptor(interceptor Interceptor) {
	if mh.builder != nil {
		mh.builder.AddInterceptor(interceptor)
	}
}

// doMsgHandler 处理普通路由消息
func (mh *msgHandler) doMsgHandler(request Request) {
	defer func() {
		if err := recover(); err != nil {
			log.Errorf("doMsgHandler panic: %v", err)
		}
	}()

	msgId := request.GetMsgID()
	handler, ok := mh.Apis[msgId]
	if !ok {
		log.Errorf("api msgID = %d is not FOUND!", msgId)
		return
	}

	// Bind the Request request to the corresponding Router relationship
	// (Request请求绑定Router对应关系)
	request.BindRouter(handler)
	request.Call()

	// 执行完成后回收 Request 对象回对象池
	PutRequest(request)
}

// doMsgHandlerSlices 处理切片路由消息
func (mh *msgHandler) doMsgHandlerSlices(request Request) {
	defer func() {
		if err := recover(); err != nil {
			log.Errorf("doMsgHandlerSlices panic: %v", err)
		}
	}()

	msgId := request.GetMsgID()
	handlers, ok := mh.RouterSlices.GetHandlers(msgId)
	if !ok {
		log.Errorf("api msgID = %d is not FOUND!", msgId)
		return
	}

	request.BindRouterSlices(handlers)
	request.RouterSlicesNext()
	// 执行完成后回收 Request 对象回对象池
	PutRequest(request)
}

// AddRouter 添加路由
func (mh *msgHandler) AddRouter(msgID uint32, router Router) {
	if _, ok := mh.Apis[msgID]; ok {
		panic(fmt.Sprintf("repeated api , msgID = %+v\n", msgID))
	}
	mh.Apis[msgID] = router

}

// AddRouterSlices 添加切片路由
func (mh *msgHandler) AddRouterSlices(msgId uint32, handler ...RouterHandler) RouterSlices {
	mh.RouterSlices.AddHandler(msgId, handler...)
	return mh.RouterSlices
}

// Group 路由分组
func (mh *msgHandler) Group(start, end uint32, Handlers ...RouterHandler) GroupRouterSlices {
	return NewGroup(start, end, mh.RouterSlices, Handlers...)
}

// Use 使用中间件
func (mh *msgHandler) Use(Handlers ...RouterHandler) RouterSlices {
	mh.RouterSlices.Use(Handlers...)
	return mh.RouterSlices
}
