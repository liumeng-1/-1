package ddos

import (
	"gale/conf"
	"gale/log"
	"net"
	"sync"
	"time"
)

// DDoSProtector DDoS防护接口
type DDoSProtector interface {
	// Allow 检查是否允许请求
	Allow(addr string) bool
	// Block 封禁IP
	Block(ip string)
	// Unblock 解封IP
	Unblock(ip string)
	// AddToWhitelist 添加到白名单
	AddToWhitelist(ip string)
	// RemoveFromWhitelist 从白名单移除
	RemoveFromWhitelist(ip string)
}

// Counter IP计数器
type Counter struct {
	mu        sync.RWMutex // 读写锁
	requests  []time.Time  // 请求时间列表，用于滑动窗口
	blocked   bool         // 是否已封禁
	blockTime time.Time    // 封禁开始时间
}

// Protector DDoS防护实现
type Protector struct {
	config    *conf.IPControlConfig // IP控制配置
	ipCounter sync.Map                // IP计数器
	whitelist map[string]bool         // IP白名单
	blacklist map[string]bool         // IP黑名单
	mutex     sync.RWMutex            // 读写锁
}

// NewProtector 创建DDoS防护中间件
func NewProtector(cfg *conf.IPControlConfig) DDoSProtector {
	whitelist := make(map[string]bool)
	blacklist := make(map[string]bool)

	// 加载白名单
	for _, ip := range cfg.Whitelist {
		whitelist[ip] = true
	}

	// 加载黑名单
	for _, ip := range cfg.Blacklist {
		blacklist[ip] = true
	}

	p := &Protector{
		config:    cfg,
		whitelist: whitelist,
		blacklist: blacklist,
	}

	// 启动清理协程
	p.Clean(5 * time.Minute) // 默认5分钟清理一次

	return p
}

// Allow 是否允许请求
func (p *Protector) Allow(addr string) bool {
	// 1. 解析IP
	ip := p.parseIP(addr)
	if ip == "" {
		log.Warnf("无效的IP地址: %s", addr)
		return false
	}

	// 2. 检查白名单
	p.mutex.RLock()
	if p.whitelist[ip] {
		p.mutex.RUnlock()

		return true
	}
	// 检查CIDR白名单
	for cidr := range p.whitelist {
		if _, ipnet, err := net.ParseCIDR(cidr); err == nil {
			if ipnet.Contains(net.ParseIP(ip)) {
				p.mutex.RUnlock()
				log.Debugf("IP %s 在CIDR白名单 %s 中", ip, cidr)
				return true
			}
		}
	}
	p.mutex.RUnlock()

	// 3. 检查黑名单
	p.mutex.RLock()
	if p.blacklist[ip] {
		p.mutex.RUnlock()
		log.Debugf("IP %s 在黑名单中", ip)
		return false
	}
	p.mutex.RUnlock()

	// 4. 获取计数器
	now := time.Now()
	var counter *Counter
	value, _ := p.ipCounter.LoadOrStore(ip, &Counter{
		requests: make([]time.Time, 0, p.config.Burst),
	})
	counter = value.(*Counter)

	counter.mu.Lock()
	defer counter.mu.Unlock()

	// 5. 检查是否已封禁
	if counter.blocked {
		if now.Sub(counter.blockTime) > p.config.BlockTime {
			counter.blocked = false
			counter.requests = counter.requests[:0]
			log.Debugf("IP %s 封禁时间已过,重置计数器", ip)
		} else {
			log.Debugf("IP %s 仍在封禁中", ip)
			return false
		}
	}

	// 6. 清理过期请求
	windowStart := now.Add(-time.Minute) // 1分钟滑动窗口
	i := 0
	for ; i < len(counter.requests); i++ {
		if counter.requests[i].After(windowStart) {
			break
		}
	}
	if i > 0 {
		counter.requests = counter.requests[i:]
	}

	// 7. 检查速率
	counter.requests = append(counter.requests, now)
	count := len(counter.requests)

	// 检查突发请求
	if count > p.config.Burst {
		counter.blocked = true
		counter.blockTime = now
		log.Warnf("IP %s 触发DDoS防护,突发请求数: %d", ip, count)
		return false
	}

	// 检查速率限制
	if count > 1 {
		duration := counter.requests[count-1].Sub(counter.requests[0]).Seconds()
		if duration > 0 {
			rate := float64(count) / duration
			if rate > p.config.RateLimit {
				counter.blocked = true
				counter.blockTime = now
				log.Warnf("IP %s 触发DDoS防护,当前速率: %.2f/s", ip, rate)
				return false
			}
		}
	}

	return true
}

// Block 封禁IP
func (p *Protector) Block(ip string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.blacklist[ip] = true
	log.Infof("IP %s 已被加入黑名单", ip)
}

// Unblock 解封IP
func (p *Protector) Unblock(ip string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	delete(p.blacklist, ip)
	log.Infof("IP %s 已从黑名单移除", ip)
}

// AddToWhitelist 添加到白名单
func (p *Protector) AddToWhitelist(ip string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.whitelist[ip] = true
	log.Infof("IP %s 已加入白名单", ip)
}

// RemoveFromWhitelist 从白名单移除
func (p *Protector) RemoveFromWhitelist(ip string) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	delete(p.whitelist, ip)
	log.Infof("IP %s 已从白名单移除", ip)
}

// Clean 清理过期的计数器
func (p *Protector) Clean(timeout time.Duration) {
	ticker := time.NewTicker(timeout)
	go func() {
		for range ticker.C {
			now := time.Now()
			cleaned := 0
			p.ipCounter.Range(func(key, value interface{}) bool {
				counter := value.(*Counter)
				if now.Sub(counter.requests[len(counter.requests)-1]) > timeout {
					p.ipCounter.Delete(key)
					cleaned++
				}
				return true
			})
			if cleaned > 0 {
				log.Debugf("已清理 %d 个过期IP计数器", cleaned)
			}
		}
	}()
}

// parseIP 解析IP地址
func (p *Protector) parseIP(addr string) string {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	return ip.String()
}
