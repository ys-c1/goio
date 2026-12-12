// Package serialize 做并发写序列化与冲突。
package serialize

// Op 是一次写操作。
type Op struct {
	Block int
	Start int
}

// Conflict 判断两操作是否冲突。
func Conflict(a, b Op) bool {
	return a.Block == b.Block && a.Start != b.Start
}

// Conflicts 返回冲突对数。
func Conflicts(ops []Op) int {
	n := 0
	for i := 0; i < len(ops); i++ {
		for j := i + 1; j < len(ops); j++ {
			if Conflict(ops[i], ops[j]) {
				n++
			}
		}
	}
	return n
}
