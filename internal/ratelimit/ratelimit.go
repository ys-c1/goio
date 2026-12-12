// Package ratelimit 做 IO 速率限制。
package ratelimit

// Limit 是限速配置。
type Limit struct {
	IOPS  int
	Burst int
}

// Allow 判断本秒能否再发。
func Allow(l Limit, used int) bool {
	if l.IOPS <= 0 || used < 0 {
		return false
	}
	cap := l.IOPS
	if l.Burst > 0 {
		cap += l.Burst
	}
	return used < cap
}

// Headroom 返回剩余额度。
func Headroom(l Limit, used int) int {
	if l.IOPS <= 0 {
		return 0
	}
	cap := l.IOPS
	if l.Burst > 0 {
		cap += l.Burst
	}
	if used >= cap {
		return 0
	}
	return cap - used
}
