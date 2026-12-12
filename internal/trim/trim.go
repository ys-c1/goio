// Package trim 做 TRIM 请求与范围合并。
package trim

// Range 是一段。
type Range struct {
	From int
	Len  int
}

// Merge 合并重叠区间，返回合并后数量。
func Merge(rs []Range) int {
	if len(rs) == 0 {
		return 0
	}
	cp := append([]Range(nil), rs...)
	for i := 1; i < len(cp); i++ {
		for j := i; j > 0 && cp[j].From < cp[j-1].From; j-- {
			cp[j], cp[j-1] = cp[j-1], cp[j]
		}
	}
	n := 1
	end := cp[0].From + cp[0].Len
	for i := 1; i < len(cp); i++ {
		if cp[i].From <= end {
			if cp[i].From+cp[i].Len > end {
				end = cp[i].From + cp[i].Len
			}
			continue
		}
		n++
		end = cp[i].From + cp[i].Len
	}
	return n
}
