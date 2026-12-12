// Package writebackio 做脏块回写与批量。
package writebackio

// Block 是脏块。
type Block struct {
	ID   int
	AgeMs int
	Dirty bool
}

// Due 返回应回写的块数。
func Due(bs []Block, age int) int {
	n := 0
	for _, b := range bs {
		if b.Dirty && b.AgeMs >= age {
			n++
		}
	}
	return n
}

// Batch 返回本批大小。
func Batch(bs []Block, max int) int {
	if max <= 0 {
		return 0
	}
	n := 0
	for _, b := range bs {
		if b.Dirty {
			n++
		}
	}
	if n > max {
		return max
	}
	return n
}
