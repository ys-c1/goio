package preread

import "testing"

func TestPreread(t *testing.T) {
	if HitRate(80, 100) != 0.8 {
		t.Fatalf("命中率应为 0.8：%v", HitRate(80, 100))
	}
	if Next(0.9, 8) != 16 {
		t.Fatal("高命中应加倍")
	}
	if Next(0.5, 8) != 8 {
		t.Fatal("中命中应保持")
	}
	if Next(0.1, 8) != 0 {
		t.Fatal("低命中应关闭")
	}
	if HitRate(0, 0) != 0 {
		t.Fatal("边界应为 0")
	}
}
