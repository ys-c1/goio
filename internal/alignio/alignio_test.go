package alignio

import "testing"

func TestAlignio(t *testing.T) {
	if Parts(10000, 4096) != 3 {
		t.Fatalf("段数应为 3：%d", Parts(10000, 4096))
	}
	if Split(10000, 4096) != 1808 {
		t.Fatalf("尾部应为 1808：%d", Split(10000, 4096))
	}
	if Parts(0, 4096) != 0 || Split(0, 4096) != 0 {
		t.Fatal("零长度应为 0")
	}
}
