package hashmap
/*
Golang 无锁线程安全 HashMap，针对最快的读取访问进行了优化。

它不是通用的 HashMap，目前对于写入密集型用途来说，写入性能很慢。
用法
uint8 键映射使用示例：

m := New[uint8, int]()
m.Set(1, 123)
value, ok := m.Get(1)
字符串键映射使用示例：

m := New[string, int]()
m.Set("amount", 123)
value, ok := m.Get("amount")
使用映射对 URL 请求进行计数：

m := New[string, *int64]()
var i int64
counter, _ := m.GetOrInsert("api/123", &i)
atomic.AddInt64(counter, 1) // increase counter
...
count := atomic.LoadInt64(counter) // read counter
*/