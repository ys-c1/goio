// Package blkcache 做块缓存命中与淘汰。
package blkcache

// Block 是缓存块。
type Block struct {
	ID   int
	Hits int
}

// Hit 判断是否命中。
func Hit(m map[int]bool, id int) bool { return m[id] }

// Victim 返回命中次数最少的块，空集合返回 -1。
func Victim(bs []Block) int {
	best := -1
	for i, b := range bs {
		if best < 0 || b.Hits < bs[best].Hits {
			best = i
		}
	}
	return best
}
