// Package preread 做预读窗口与命中率。
package preread

// HitRate 返回预读命中率。
func HitRate(used, fetched int) float64 {
	if fetched <= 0 || used < 0 {
		return 0
	}
	if used > fetched {
		return 1
	}
	return float64(used) / float64(fetched)
}

// Next 返回下一次预读块数。
func Next(rate float64, base int) int {
	if base <= 0 || rate < 0.3 {
		return 0
	}
	if rate >= 0.8 {
		return base * 2
	}
	return base
}
