// Package alignio 做 IO 对齐与拆分。
package alignio

// Parts 返回按块大小切分的段数。
func Parts(size, block int) int {
	if size <= 0 || block <= 0 {
		return 0
	}
	return (size + block - 1) / block
}

// Split 返回不足一块的尾部大小。
func Split(size, block int) int {
	if size <= 0 || block <= 0 {
		return 0
	}
	return size % block
}
