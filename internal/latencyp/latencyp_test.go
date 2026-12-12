package latencyp

import "testing"

func TestLatencyp(t *testing.T) {
	xs := []int{1, 2, 3, 100}
	if Percentile(xs, 99) != 100 {
		t.Fatalf("p99 应为 100：%d", Percentile(xs, 99))
	}
	if Percentile(xs, 50) != 2 {
		t.Fatalf("p50 应为 2：%d", Percentile(xs, 50))
	}
	if Percentile(nil, 99) != 0 || Percentile(xs, 0) != 0 {
		t.Fatal("边界应为 0")
	}
}
