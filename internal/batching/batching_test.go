package batching

import "testing"

func TestBatching(t *testing.T) {
	if Size(100, 10, 0, 5) != 10 {
		t.Fatal("满批应发送")
	}
	if Size(3, 10, 0, 5) != 0 {
		t.Fatal("未满批且未超时应等待")
	}
	if Size(3, 10, 5, 5) != 3 {
		t.Fatal("超时应发送")
	}
	if Size(0, 10, 5, 5) != 0 {
		t.Fatal("空批应为 0")
	}
	if Size(3, 0, 5, 5) != 0 {
		t.Fatal("上限非法应为 0")
	}
}
