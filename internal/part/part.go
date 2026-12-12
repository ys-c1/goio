// Package part 做分区表与对齐校验。
package part

// Partition 是一个分区。
type Partition struct {
	Start int
	End   int
}

// Valid 判断分区是否合法。
func Valid(p Partition) bool {
	if p.Start < 0 || p.End <= p.Start {
		return false
	}
	return true
}

// Overlaps 判断两个分区是否重叠。
func Overlaps(a, b Partition) bool {
	return a.Start < b.End && b.Start < a.End
}
