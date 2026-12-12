// Package directio 做直写与页缓存旁路检查。
package directio

// Path 是一条路径。
type Path struct {
	Name       string
	Bypass     bool
	Aligned    bool
}

// Usable 判断直写路径是否可用。
func Usable(p Path) bool {
	if !p.Bypass {
		return false
	}
	return p.Aligned
}

// Fallback 返回需要回退到缓存的路径数。
func Fallback(ps []Path) int {
	n := 0
	for _, p := range ps {
		if !Usable(p) {
			n++
		}
	}
	return n
}
