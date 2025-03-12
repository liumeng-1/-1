/**
 * @author uuxia
 * @date 15:56 2023/3/10
 * @description 责任链模式
 **/
package engine

import (
	"gale/codec"
)

// Responsibility chain
// (责任链接口)
type Chain interface {
	Request() IcReq                                  // 获取当前责任链中的请求数据(当前拦截器)
	GetIMessage() codec.Message                      // 从Chain中获取IMessage
	Proceed(IcReq) IcResp                            // 进入并执行下一个拦截器，且将请求数据传递给下一个拦截器
	ProceedWithIMessage(codec.Message, IcReq) IcResp // 通过IMessage和解码后数据进入下一个责任链任务
}

// 拦截器请求数据接口
type IcReq interface{}

// 拦截器输出数据接口
type IcResp interface{}

// 责任链实现结构体
type chain struct {
	req          IcReq         // 当前请求数据
	position     int           // 当前执行到的拦截器位置
	interceptors []Interceptor // 拦截器列表
}

// 创建新的责任链
func NewChain(list []Interceptor, pos int, req IcReq) Chain {
	return &chain{
		req:          req,
		position:     pos,
		interceptors: list,
	}
}

// 获取当前请求数据
func (c *chain) Request() IcReq {
	return c.req
}

// 执行下一个拦截器
// 核心方法: 负责链式调用下一个拦截器
func (c *chain) Proceed(request IcReq) IcResp {

	// 如果还有拦截器未执行
	if c.position < len(c.interceptors) {

		// 创建新的责任链,position加1表示执行下一个拦截器
		chain := NewChain(c.interceptors, c.position+1, request)

		// 获取当前位置的拦截器
		interceptor := c.interceptors[c.position]
		// 执行当前拦截器的处理方法
		response := interceptor.Intercept(chain)

		return response
	}

	return request
}

// 从Chain中获取IMessage
func (c *chain) GetIMessage() codec.Message {
	req := c.Request()
	if req == nil {
		return nil
	}

	iRequest := c.ShouldIRequest(req)
	if iRequest == nil {
		return nil
	}

	return iRequest.GetMessage()
}

// 通过IMessage和解码后数据进入下一个责任链任务
// iMessage: 解码后的IMessage
// response: 解码后的数据
func (c *chain) ProceedWithIMessage(iMessage codec.Message, response IcReq) IcResp {
	if iMessage == nil || response == nil {
		return c.Proceed(c.Request())
	}

	req := c.Request()
	if req == nil {
		return c.Proceed(c.Request())
	}

	iRequest := c.ShouldIRequest(req)
	if iRequest == nil {
		return c.Proceed(c.Request())
	}

	// 设置请求的响应数据,用于下一次请求
	iRequest.SetResponse(response)

	return c.Proceed(iRequest)
}

// 判断是否是IRequest类型
// 用于类型安全检查
func (c *chain) ShouldIRequest(icReq IcReq) Request {
	if icReq == nil {
		return nil
	}

	switch icReq.(type) {
	case Request:
		return icReq.(Request)
	default:
		return nil
	}
}
