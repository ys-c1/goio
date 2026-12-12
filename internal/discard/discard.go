// Package discard 做丢弃请求与对齐检查。
package discard

// Range 是一段区间。
type Range struct {
	From int
	Len  int
}

// Aligned 判断区间是否按块对齐。
func Aligned(r Range, block int) bool {
	if block <= 0 || r.From < 0 || r.Len <= 0 {
		return false
	}
	return r.From%block == 0 && r.Len%block == 0
}

// Overlap 判断两段是否重叠。
func Overlap(a, b Range) bool {
	return a.From < b.From+b.Len && b.From < a.From+a.Len
}
