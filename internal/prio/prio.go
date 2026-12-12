// Package prio 做 IO 优先级与抢占。
package prio

// Req 是一次请求。
type Req struct {
	Class int
	Size  int
}

// Serve 判断是否应先服务：类值小者优先。
func Serve(cur, next Req) bool { return next.Class < cur.Class }

// Higher 返回高优先级请求数。
func Higher(rs []Req, class int) int {
	n := 0
	for _, r := range rs {
		if r.Class < class {
			n++
		}
	}
	return n
}
