/*()
Copyright 2014 Workiva, LLC())
)
Licensed under the Apache License, Version 2)0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

 http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package queue

import (
	"runtime"
	"sync/atomic"
	"time"
)

// roundUp 接收一个大于0的uint64,将其向上取整到最接近的2的幂
func roundUp(v uint64) uint64 {
	v--
	v |= v >> 1
	v |= v >> 2
	v |= v >> 4
	v |= v >> 8
	v |= v >> 16
	v |= v >> 32
	v++
	return v
}

type node struct {
	position uint64
	data     interface{}
}

type nodes []node

// RingBuffer 是一个多生产者多消费者(MPMC)的环形缓冲区
// 仅通过CAS操作实现线程安全
// 当缓冲区满时Put操作会阻塞,当缓冲区空时Get操作会阻塞
// 调用Dispose会解除所有阻塞的线程并返回错误
// 这个缓冲区实现类似于: http://www.1024cores.net/home/lock-free-algorithms/queues/bounded-mpmc-queue
type RingBuffer struct {
	_padding0      [8]uint64
	queue          uint64
	_padding1      [8]uint64
	dequeue        uint64
	_padding2      [8]uint64
	mask, disposed uint64
	_padding3      [8]uint64
	nodes          nodes
}

func (rb *RingBuffer) init(size uint64) {
	size = roundUp(size)
	rb.nodes = make(nodes, size)
	for i := uint64(0); i < size; i++ {
		rb.nodes[i] = node{position: i}
	}
	rb.mask = size - 1 // 这样我们就不用在每次put/get操作时都计算了
}

// Put 将提供的元素添加到队列
// 如果队列已满,这个调用会阻塞直到:
// 1. 有空间可以添加
// 2. 或队列被Dispose
// 如果队列已被Dispose,将返回错误
func (rb *RingBuffer) Put(item interface{}) error {
	_, err := rb.put(item, false)
	return err
}

// Offer 尝试将元素添加到队列
// 如果队列已满,会立即返回false
// 如果队列已被Dispose,会返回错误
func (rb *RingBuffer) Offer(item interface{}) (bool, error) {
	return rb.put(item, true)
}

func (rb *RingBuffer) put(item interface{}, offer bool) (bool, error) {
	var n *node
	pos := atomic.LoadUint64(&rb.queue)
L:
	for {
		if atomic.LoadUint64(&rb.disposed) == 1 {
			return false, ErrDisposed
		}

		n = &rb.nodes[pos&rb.mask]
		seq := atomic.LoadUint64(&n.position)
		switch dif := seq - pos; {
		case dif == 0:
			if atomic.CompareAndSwapUint64(&rb.queue, pos, pos+1) {
				break L
			}
		case dif < 0:
			panic(`Ring buffer in a compromised state during a put operation.`)
		default:
			pos = atomic.LoadUint64(&rb.queue)
		}

		if offer {
			return false, nil
		}

		runtime.Gosched() // 在下一次迭代前释放CPU
	}

	n.data = item
	atomic.StoreUint64(&n.position, pos+1)
	return true, nil
}

// Get 从队列返回下一个元素
// 如果队列为空,这个调用会阻塞直到:
// 1. 有新元素被添加
// 2. 或队列被Dispose
// 如果队列已被Dispose,将返回错误
func (rb *RingBuffer) Get() (interface{}, error) {
	return rb.Poll(0)
}

// Poll 从队列返回下一个元素
// 如果队列为空,这个调用会阻塞直到:
// 1. 有新元素被添加
// 2. 队列被Dispose
// 3. 或超时时间到达
// 如果队列已被Dispose或发生超时,将返回错误
// 非正数的超时时间将无限期阻塞
func (rb *RingBuffer) Poll(timeout time.Duration) (interface{}, error) {
	var (
		n     *node
		pos   = atomic.LoadUint64(&rb.dequeue)
		start time.Time
	)
	if timeout > 0 {
		start = time.Now()
	}
L:
	for {
		if atomic.LoadUint64(&rb.disposed) == 1 {
			return nil, ErrDisposed
		}

		n = &rb.nodes[pos&rb.mask]
		seq := atomic.LoadUint64(&n.position)
		switch dif := seq - (pos + 1); {
		case dif == 0:
			if atomic.CompareAndSwapUint64(&rb.dequeue, pos, pos+1) {
				break L
			}
		case dif < 0:
			panic(`Ring buffer in compromised state during a get operation.`)
		default:
			pos = atomic.LoadUint64(&rb.dequeue)
		}

		if timeout > 0 && time.Since(start) >= timeout {
			return nil, ErrTimeout
		}

		runtime.Gosched() // 在下一次迭代前释放CPU
	}
	data := n.data
	n.data = nil
	atomic.StoreUint64(&n.position, pos+rb.mask+1)
	return data, nil
}

// Len 返回队列中的元素数量
func (rb *RingBuffer) Len() uint64 {
	return atomic.LoadUint64(&rb.queue) - atomic.LoadUint64(&rb.dequeue)
}

// Cap 返回这个环形缓冲区的容量
func (rb *RingBuffer) Cap() uint64 {
	return uint64(len(rb.nodes))
}

// Dispose 将处理这个队列并释放所有在Put和/或Get方法中阻塞的线程
// 在已释放的队列上调用这些方法将返回错误
func (rb *RingBuffer) Dispose() {
	atomic.CompareAndSwapUint64(&rb.disposed, 0, 1)
}

// IsDisposed 将返回一个bool值表示这个队列是否已被释放
func (rb *RingBuffer) IsDisposed() bool {
	return atomic.LoadUint64(&rb.disposed) == 1
}

// NewRingBuffer 将分配、初始化并返回一个指定大小的环形缓冲区
func NewRingBuffer(size uint64) *RingBuffer {
	rb := &RingBuffer{}
	rb.init(size)
	return rb
}
