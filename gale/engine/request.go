package engine

import (
	"gale/codec"

	"sync"
)

type (
	HandleStep int
	// (函数消息接口)
	IFuncRequest interface {
		CallFunc()
	}
	// (实际上是把客户端请求的连接信息 和 请求的数据 包装到了 Request里)
	Request interface {
		GetConnection() Connection // Get the connection information of the request(获取请求连接信息)

		GetData() []byte  // Get the data of the request message(获取请求消息的数据)
		GetMsgID() uint32 // Get the message ID of the request(获取请求的消息ID)

		GetMessage() codec.Message // Get the raw data of the request message (获取请求消息的原始数据 add by uuxia 2023-03-10)

		GetResponse() IcResp // Get the serialized data after parsing(获取解析完后序列化数据)
		SetResponse(IcResp)  // Set the serialized data after parsing(设置解析完后序列化数据)

		BindRouter(router Router) // Bind which router handles this request(绑定这次请求由哪个路由处理)
		// Move on to the next handler to start execution, but the function that calls this method will execute in reverse order of their order
		// (转进到下一个处理器开始执行 但是调用此方法的函数会根据先后顺序逆序执行)
		Call()

		//erminate the execution of the processing function, but the function that calls this method will be executed until completion
		// 终止处理函数的运行 但调用此方法的函数会执行完毕
		Abort()

		//Specify which Handler function to execute next in the Handle
		// (指定接下来的Handle去执行哪个Handler函数)
		// Be careful, it will cause loop calling
		// (慎用，会导致循环调用)
		Goto(HandleStep)

		// New router operation
		// (新路由操作)
		BindRouterSlices([]RouterHandler)

		// Execute the next function
		// (执行下一个函数)
		RouterSlicesNext()

		//Set 在 Request 中存放一个上下文
		Set(key string, value any)
		//Get 从 Request 中获取一个上下文信息
		Get(key string) (value any, exists bool)
	}
)

type BaseRequest struct{}

func (br *BaseRequest) GetConnection() Connection        { return nil }
func (br *BaseRequest) GetData() []byte                  { return nil }
func (br *BaseRequest) GetMsgID() uint32                 { return 0 }
func (br *BaseRequest) GetMessage() codec.Message        { return nil }
func (br *BaseRequest) GetResponse() IcResp              { return nil }
func (br *BaseRequest) SetResponse(resp IcResp)          {}
func (br *BaseRequest) BindRouter(router Router)         {}
func (br *BaseRequest) Call()                            {}
func (br *BaseRequest) Abort()                           {}
func (br *BaseRequest) Goto(HandleStep)                  {}
func (br *BaseRequest) BindRouterSlices([]RouterHandler) {}
func (br *BaseRequest) RouterSlicesNext()                {}

func (br *BaseRequest) Set(key string, value any)               {}
func (br *BaseRequest) Get(key string) (value any, exists bool) { return nil, false }

const (
	PRE_HANDLE  HandleStep = iota //用于预处理的PreHandle
	HANDLE                        // Handle for processing
	POST_HANDLE                   // PostHandle用于后处理

	HANDLE_OVER
)

var RequestPool = new(sync.Pool)

func init() {
	RequestPool.New = func() any {
		return allocateRequest()
	}
}

// Request 请求
type request struct {
	BaseRequest
	conn     Connection             // the connection which has been established with the client(已经和客户端建立好的连接)
	msg      codec.Message          // the request data sent by the client(客户端请求的数据)
	router   Router                 // the router that handles this request(请求处理的函数)
	steps    HandleStep             // used to control the execution of router functions(用来控制路由函数执行)
	stepLock sync.RWMutex           // concurrency lock(并发互斥)
	needNext bool                   // whether to execute the next router function(是否需要执行下一个路由函数)
	icResp   IcResp                 // response data returned by the interceptors (拦截器返回数据)
	handlers []RouterHandler        // router function slice(路由函数切片)
	index    int8                   // router function slice index(路由函数切片索引)
	keys     map[string]any // keys 路由处理时可能会存取的上下文信息
}

func (r *request) GetResponse() IcResp {
	return r.icResp
}

func (r *request) SetResponse(response IcResp) {
	r.icResp = response
}

func NewRequest(conn Connection, msg codec.Message) Request {
	req := new(request)
	req.steps = PRE_HANDLE
	req.conn = conn
	req.msg = msg
	req.stepLock = sync.RWMutex{}
	req.needNext = true
	req.index = -1
	return req
}

func GetRequest(conn Connection, msg codec.Message) Request {

	// 根据当前模式判断是否使用对象池

	// 从对象池中取得一个 Request 对象,如果池子中没有可用的 Request 对象则会调用 allocateRequest 函数构造一个新的对象分配
	r := RequestPool.Get().(*request)
	// 因为取出的 Request 对象可能是已存在也可能是新构造的,无论是哪种情况都应该初始化再返回使用
	r.Reset(conn, msg)
	return r

}

func PutRequest(request Request) {

	RequestPool.Put(request)

}

func allocateRequest() Request {
	req := new(request)
	req.steps = PRE_HANDLE
	req.needNext = true
	req.index = -1
	return req
}

func (r *request) Reset(conn Connection, msg codec.Message) {
	r.steps = PRE_HANDLE
	r.conn = conn
	r.msg = msg
	r.needNext = true
	r.index = -1
	r.keys = nil

}

// Set 在 Request 中存放一个上下文，如果 keys 为空会实例化一个
func (r *request) Set(key string, value any) {
	r.stepLock.Lock()
	if r.keys == nil {
		r.keys = make(map[string]any)
	}

	r.keys[key] = value
	r.stepLock.Unlock()
}

// Get 在 Request 中取出一个上下文信息
func (r *request) Get(key string) (value any, exists bool) {
	r.stepLock.RLock()
	value, exists = r.keys[key]
	r.stepLock.RUnlock()
	return
}

func (r *request) GetMessage() codec.Message {
	return r.msg
}

func (r *request) GetConnection() Connection {
	return r.conn
}

func (r *request) GetData() []byte {
	return r.msg.GetData()
}

func (r *request) GetMsgID() uint32 {
	return r.msg.GetMsgID()
}

func (r *request) BindRouter(router Router) {
	r.router = router
}

func (r *request) next() {
	if r.needNext == false {
		r.needNext = true
		return
	}

	r.stepLock.Lock()
	r.steps++
	r.stepLock.Unlock()
}

func (r *request) Goto(step HandleStep) {
	r.stepLock.Lock()
	r.steps = step
	r.needNext = false
	r.stepLock.Unlock()
}

func (r *request) Call() {

	if r.router == nil {
		return
	}

	for r.steps < HANDLE_OVER {
		switch r.steps {
		case PRE_HANDLE:
			r.router.PreHandle(r)
		case HANDLE:
			r.router.Handle(r)
		case POST_HANDLE:
			r.router.PostHandle(r)
		}

		r.next()
	}

	r.steps = PRE_HANDLE
}

func (r *request) Abort() {
	r.stepLock.Lock()
	r.steps = HANDLE_OVER
	r.stepLock.Unlock()
}

// BindRouterSlices New version
func (r *request) BindRouterSlices(handlers []RouterHandler) {
	r.handlers = handlers
}

func (r *request) RouterSlicesNext() {
	r.index++
	for r.index < int8(len(r.handlers)) {
		r.handlers[r.index](r)
		r.index++
	}
}
