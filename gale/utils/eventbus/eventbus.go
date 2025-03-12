package eventbus

import (
	"fmt"
	"reflect"
	"sync"
)

// BusSubscriber 定义与订阅相关的总线行为
type BusSubscriber interface {
	// Subscribe 订阅一个主题
	Subscribe(topic string, fn interface{}) error
	// SubscribeAsync 以异步回调的方式订阅一个主题
	SubscribeAsync(topic string, fn interface{}, transactional bool) error
	// SubscribeOnce 订阅一个主题一次
	SubscribeOnce(topic string, fn interface{}) error
	// SubscribeOnceAsync 以异步回调的方式订阅一个主题一次
	SubscribeOnceAsync(topic string, fn interface{}) error
	// Unsubscribe 移除为主题定义的回调
	Unsubscribe(topic string, handler interface{}) error
}

// BusPublisher 定义与发布相关的总线行为
type BusPublisher interface {
	// Publish 执行为主题定义的回调
	Publish(topic string, args ...interface{})
}

// BusController 定义总线控制行为（检查处理程序的存在性，同步）
type BusController interface {
	// HasCallback 如果存在任何回调订阅到主题，则返回 true
	HasCallback(topic string) bool
	// WaitAsync 等待所有异步回调完成
	WaitAsync()
}

// Bus 包含全局（订阅、发布、控制）总线行为
type Bus interface {
	BusController
	BusSubscriber
	BusPublisher
}

// EventBus - 处理程序和回调的容器。
type EventBus struct {
	handlers map[string][]*eventHandler
	lock     sync.Mutex // 用于保护 map 的锁
	wg       sync.WaitGroup
}

type eventHandler struct {
	callBack      reflect.Value
	flagOnce      bool
	async         bool
	transactional bool
	sync.Mutex    // lock for an event handler - useful for running async callbacks serially
}

// New 返回一个新的 EventBus，带有空的处理程序。
func New() Bus {
	b := &EventBus{
		make(map[string][]*eventHandler),
		sync.Mutex{},
		sync.WaitGroup{},
	}
	return Bus(b)
}

// doSubscribe 处理订阅逻辑，并由公共的 Subscribe 函数使用
func (bus *EventBus) doSubscribe(topic string, fn interface{}, handler *eventHandler) error {
	bus.lock.Lock()
	defer bus.lock.Unlock()
	if !(reflect.TypeOf(fn).Kind() == reflect.Func) {
		return fmt.Errorf("%s is not of type reflect.Func", reflect.TypeOf(fn).Kind())
	}
	bus.handlers[topic] = append(bus.handlers[topic], handler)
	return nil
}

// Subscribe 订阅一个主题。
// 如果 `fn` 不是一个函数，则返回错误。
func (bus *EventBus) Subscribe(topic string, fn interface{}) error {
	return bus.doSubscribe(topic, fn, &eventHandler{
		reflect.ValueOf(fn), false, false, false, sync.Mutex{},
	})
}

// SubscribeAsync 以异步回调的方式订阅一个主题
// Transactional 确定后续回调是串行执行（true）还是并发执行（false）
// 如果 `fn` 不是一个函数，则返回错误。
func (bus *EventBus) SubscribeAsync(topic string, fn interface{}, transactional bool) error {
	return bus.doSubscribe(topic, fn, &eventHandler{
		reflect.ValueOf(fn), false, true, transactional, sync.Mutex{},
	})
}

// SubscribeOnce 订阅一个主题一次。处理程序将在执行后被移除。
// 如果 `fn` 不是一个函数，则返回错误。
func (bus *EventBus) SubscribeOnce(topic string, fn interface{}) error {
	return bus.doSubscribe(topic, fn, &eventHandler{
		reflect.ValueOf(fn), true, false, false, sync.Mutex{},
	})
}

// SubscribeOnceAsync 以异步回调的方式订阅一个主题一次
// 处理程序将在执行后被移除。
// 如果 `fn` 不是一个函数，则返回错误。
func (bus *EventBus) SubscribeOnceAsync(topic string, fn interface{}) error {
	return bus.doSubscribe(topic, fn, &eventHandler{
		reflect.ValueOf(fn), true, true, false, sync.Mutex{},
	})
}

// HasCallback 如果存在任何回调订阅到主题，则返回 true。
func (bus *EventBus) HasCallback(topic string) bool {
	bus.lock.Lock()
	defer bus.lock.Unlock()
	_, ok := bus.handlers[topic]
	if ok {
		return len(bus.handlers[topic]) > 0
	}
	return false
}

// Unsubscribe 移除为主题定义的回调。
// 如果没有回调订阅到主题，则返回错误。
func (bus *EventBus) Unsubscribe(topic string, handler interface{}) error {
	bus.lock.Lock()
	defer bus.lock.Unlock()
	if _, ok := bus.handlers[topic]; ok && len(bus.handlers[topic]) > 0 {
		bus.removeHandler(topic, bus.findHandlerIdx(topic, reflect.ValueOf(handler)))
		return nil
	}
	return fmt.Errorf("topic %s doesn't exist", topic)
}

// Publish 执行为主题定义的回调。任何额外的参数将被传递给回调。
func (bus *EventBus) Publish(topic string, args ...interface{}) {
	bus.lock.Lock() // will unlock if handler is not found or always after setUpPublish
	defer bus.lock.Unlock()
	if handlers, ok := bus.handlers[topic]; ok && 0 < len(handlers) {
		// Handlers slice may be changed by removeHandler and Unsubscribe during iteration,
		// so make a copy and iterate the copied slice.
		copyHandlers := make([]*eventHandler, len(handlers))
		copy(copyHandlers, handlers)
		for i, handler := range copyHandlers {
			if handler.flagOnce {
				bus.removeHandler(topic, i)
			}
			if !handler.async {
				bus.doPublish(handler, topic, args...)
			} else {
				bus.wg.Add(1)
				if handler.transactional {
					bus.lock.Unlock()
					handler.Lock()
					bus.lock.Lock()
				}
				go bus.doPublishAsync(handler, topic, args...)
			}
		}
	}
}

// doPublish 执行回调
func (bus *EventBus) doPublish(handler *eventHandler, topic string, args ...interface{}) {
	passedArguments := bus.setUpPublish(handler, args...)
	handler.callBack.Call(passedArguments)
}

// doPublishAsync 异步执行回调
func (bus *EventBus) doPublishAsync(handler *eventHandler, topic string, args ...interface{}) {
	defer bus.wg.Done()
	if handler.transactional {
		defer handler.Unlock()
	}
	bus.doPublish(handler, topic, args...)
}

// removeHandler 移除指定主题的处理程序
func (bus *EventBus) removeHandler(topic string, idx int) {
	if _, ok := bus.handlers[topic]; !ok {
		return
	}
	l := len(bus.handlers[topic])

	if !(0 <= idx && idx < l) {
		return
	}

	copy(bus.handlers[topic][idx:], bus.handlers[topic][idx+1:])
	bus.handlers[topic][l-1] = nil // or the zero value of T
	bus.handlers[topic] = bus.handlers[topic][:l-1]
}

// findHandlerIdx 查找处理程序的索引
func (bus *EventBus) findHandlerIdx(topic string, callback reflect.Value) int {
	if _, ok := bus.handlers[topic]; ok {
		for idx, handler := range bus.handlers[topic] {
			if handler.callBack.Type() == callback.Type() &&
				handler.callBack.Pointer() == callback.Pointer() {
				return idx
			}
		}
	}
	return -1
}

// setUpPublish 设置发布时的参数
func (bus *EventBus) setUpPublish(callback *eventHandler, args ...interface{}) []reflect.Value {
	funcType := callback.callBack.Type()
	passedArguments := make([]reflect.Value, len(args))
	for i, v := range args {
		if v == nil {
			passedArguments[i] = reflect.New(funcType.In(i)).Elem()
		} else {
			passedArguments[i] = reflect.ValueOf(v)
		}
	}

	return passedArguments
}

// WaitAsync 等待所有异步回调完成
func (bus *EventBus) WaitAsync() {
	bus.wg.Wait()
}
