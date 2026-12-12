// Package latencyp 做延迟分位统计。
package latencyp

// Percentile 返回分位值。
func Percentile(xs []int, p int) int {
	if len(xs) == 0 {
		return 0
	}
	if p <= 0 {
		return 0
	}
	if p > 100 {
		p = 100
	}
	cp := append([]int(nil), xs...)
	for i := 1; i < len(cp); i++ {
		for j := i; j > 0 && cp[j] < cp[j-1]; j-- {
			cp[j], cp[j-1] = cp[j-1], cp[j]
		}
	}
	idx := (len(cp)*p + 99) / 100
	if idx < 1 {
		idx = 1
	}
	if idx > len(cp) {
		idx = len(cp)
	}
	return cp[idx-1]
}
