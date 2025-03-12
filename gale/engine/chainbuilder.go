/**
 * @author uuxia
 * @date 15:57 2023/3/10
 * @description 拦截器管理
 **/

package engine

// Interceptor
// (拦截器)
type Interceptor interface {
	// The interception method of the interceptor (defined by the developer)
	// (拦截器的拦截处理方法,由开发者定义)
	Intercept(Chain) IcResp
}

// chainBuilder is a builder for creating a chain of interceptors.
// (责任链构造器)
type chainBuilder struct {
	body       []Interceptor
	head, tail Interceptor
}

// 创建新的责任链构造器
func newChainBuilder() *chainBuilder {
	return &chainBuilder{
		body: make([]Interceptor, 0),
	}
}

// 头部添加拦截器
func (ic *chainBuilder) Head(interceptor Interceptor) {
	ic.head = interceptor
}

// 尾部添加拦截器
func (ic *chainBuilder) Tail(interceptor Interceptor) {
	ic.tail = interceptor
}

// 添加拦截器
func (ic *chainBuilder) AddInterceptor(interceptor Interceptor) {
	ic.body = append(ic.body, interceptor)
}

// 执行所有拦截器
func (ic *chainBuilder) Execute(req IcReq) IcResp {

	// 将所有拦截器放入构建器
	var interceptors []Interceptor
	if ic.head != nil {
		interceptors = append(interceptors, ic.head)
	}
	if len(ic.body) > 0 {
		interceptors = append(interceptors, ic.body...)
	}
	if ic.tail != nil {
		interceptors = append(interceptors, ic.tail)
	}

	// 创建新的拦截器链并执行每个拦截器
	chain := NewChain(interceptors, 0, req)

	// 执行链
	return chain.Proceed(req)
}
