package trim

import "testing"

func TestTrim(t *testing.T) {
	if Merge([]Range{{0, 100}, {50, 100}}) != 1 {
		t.Fatal("重叠应合并为 1")
	}
	if Merge([]Range{{0, 10}, {100, 10}}) != 2 {
		t.Fatal("分离应为 2")
	}
	if Merge(nil) != 0 {
		t.Fatal("空集合应为 0")
	}
}
