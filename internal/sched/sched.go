// Package sched 做 IO 调度与顺序偏好。
package sched

// Req 是一次 IO。
type Req struct {
	Block int
	Seq   bool
}

// Ordered 判断队列是否按块号有序。
func Ordered(rs []Req) bool {
	for i := 1; i < len(rs); i++ {
		if rs[i].Block < rs[i-1].Block {
			return false
		}
	}
	return true
}

// Mergeable 判断相邻两块能否合并。
func Mergeable(a, b Req) bool {
	return b.Block == a.Block+1 && a.Seq && b.Seq
}
