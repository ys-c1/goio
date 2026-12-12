// Package batching 做批提交与延迟权衡。
package batching

// Size 返回本批大小：超过延迟上限则立即发。
func Size(pending, max int, waitedMs, maxWaitMs int) int {
	if pending <= 0 || max <= 0 {
		return 0
	}
	if maxWaitMs > 0 && waitedMs >= maxWaitMs {
		if pending > max {
			return max
		}
		return pending
	}
	if pending >= max {
		return max
	}
	return 0
}
