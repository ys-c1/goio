package badblk

import "testing"

func TestBadblk(t *testing.T) {
	bs := []Block{{ID: 1, Bad: true}, {ID: 2, Bad: true, Mapped: true}, {ID: 3}}
	if Pending(bs) != 1 {
		t.Fatalf("待重映射应为 1：%d", Pending(bs))
	}
	if n := Isolate(bs, []int{3, 1}); n != 1 {
		t.Fatalf("新标记应为 1：%d", n)
	}
	if Pending(bs) != 2 {
		t.Fatalf("待处理应为 2：%d", Pending(bs))
	}
}
