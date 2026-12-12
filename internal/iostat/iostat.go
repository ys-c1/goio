// Package iostat 做 IO 统计与吞吐估算。
package iostat

// Stat 是统计值。
type Stat struct {
	Bytes   int64
	Elapsed int
	Ops     int
}

// MBps 返回每秒兆字节。
func MBps(s Stat) float64 {
	if s.Bytes <= 0 || s.Elapsed <= 0 {
		return 0
	}
	return float64(s.Bytes) / 1048576.0 / (float64(s.Elapsed) / 1000.0)
}

// IOPS 返回每秒操作数。
func IOPS(s Stat) float64 {
	if s.Ops <= 0 || s.Elapsed <= 0 {
		return 0
	}
	return float64(s.Ops) / (float64(s.Elapsed) / 1000.0)
}
