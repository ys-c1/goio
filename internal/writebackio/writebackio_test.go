package writebackio

import "testing"

func TestWritebackio(t *testing.T) {
	bs := []Block{{ID: 1, AgeMs: 100, Dirty: true}, {ID: 2, AgeMs: 10, Dirty: true}, {ID: 3}}
	if Due(bs, 50) != 1 {
		t.Fatalf("应回写 1：%d", Due(bs, 50))
	}
	if Batch(bs, 5) != 2 {
		t.Fatalf("批大小应为 2：%d", Batch(bs, 5))
	}
	if Batch(bs, 1) != 1 {
		t.Fatal("应受上限约束")
	}
	if Batch(bs, 0) != 0 {
		t.Fatal("上限非法应为 0")
	}
}
