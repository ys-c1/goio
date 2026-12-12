package directio

import "testing"

func TestDirectio(t *testing.T) {
	if !Usable(Path{Name: "a", Bypass: true, Aligned: true}) {
		t.Fatal("应可用")
	}
	if Usable(Path{Name: "b", Bypass: true}) {
		t.Fatal("未对齐不应可用")
	}
	ps := []Path{{Name: "a", Bypass: true, Aligned: true}, {Name: "b"}}
	if Fallback(ps) != 1 {
		t.Fatalf("回退应为 1：%d", Fallback(ps))
	}
}
