// Package retryio 做 IO 重试与退避。
package retryio

// Attempt 是一次尝试。
type Attempt struct {
	N      int
	Failed bool
}

// Next 返回下一次退避毫秒数。
func Next(a Attempt) int {
	if a.N <= 0 {
		return 0
	}
	d := 10
	for i := 1; i < a.N; i++ {
		d *= 2
		if d > 1000 {
			return 1000
		}
	}
	return d
}

// Exhausted 判断是否超过次数。
func Exhausted(a Attempt, max int) bool {
	if max <= 0 {
		return true
	}
	return a.N >= max
}
