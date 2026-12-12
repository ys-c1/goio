// Package mergeio 做请求合并与批大小。
package mergeio

// Req 是一次请求。
type Req struct {
	Block int
	Size  int
}

// Merged 返回合并后的请求数。
func Merged(rs []Req, maxSize int) int {
	if len(rs) == 0 || maxSize <= 0 {
		return len(rs)
	}
	n := 1
	cur := 0
	for _, r := range rs {
		if cur+r.Size > maxSize {
			n++
			cur = 0
		}
		cur += r.Size
	}
	return n
}

// Saved 返回合并节省的请求数。
func Saved(rs []Req, maxSize int) int {
	d := len(rs) - Merged(rs, maxSize)
	if d < 0 {
		return 0
	}
	return d
}
