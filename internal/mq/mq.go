// Package mq 做多队列与负载分配。
package mq

// Queues 返回每队列的请求数。
func Queues(reqs, n int) ([]int, bool) {
	if reqs < 0 || n <= 0 {
		return nil, false
	}
	out := make([]int, n)
	for i := 0; i < reqs; i++ {
		out[i%n]++
	}
	return out, true
}

// Skew 返回极差。
func Skew(v []int) int {
	if len(v) == 0 {
		return 0
	}
	min, max := v[0], v[0]
	for _, x := range v {
		if x < min {
			min = x
		}
		if x > max {
			max = x
		}
	}
	return max - min
}
