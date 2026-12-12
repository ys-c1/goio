// Package depth 做队列深度与背压。
package depth

// State 是队列状态。
type State struct {
	Depth int
	Max   int
}

// Full 判断是否已满。
func (s State) Full() bool {
	if s.Max <= 0 {
		return false
	}
	return s.Depth >= s.Max
}

// Pressure 返回占用率。
func (s State) Pressure() float64 {
	if s.Max <= 0 {
		return 0
	}
	return float64(s.Depth) / float64(s.Max)
}
