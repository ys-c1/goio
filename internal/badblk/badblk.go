// Package badblk 做坏块标记与隔离。
package badblk

// Block 是一块。
type Block struct {
	ID    int
	Bad   bool
	Mapped bool
}

// Pending 返回未重映射的坏块数。
func Pending(bs []Block) int {
	n := 0
	for _, b := range bs {
		if b.Bad && !b.Mapped {
			n++
		}
	}
	return n
}

// Isolate 标记指定块为坏，返回新标记数。
func Isolate(bs []Block, ids []int) int {
	want := map[int]bool{}
	for _, id := range ids {
		want[id] = true
	}
	n := 0
	for i := range bs {
		if want[bs[i].ID] && !bs[i].Bad {
			bs[i].Bad = true
			n++
		}
	}
	return n
}
