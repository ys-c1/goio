package discard

import "testing"

func TestDiscard(t *testing.T) {
	if !Aligned(Range{From: 0, Len: 4096}, 4096) {
		t.Fatal("应判对齐")
	}
	if Aligned(Range{From: 1, Len: 4096}, 4096) {
		t.Fatal("未对齐不应通过")
	}
	if Aligned(Range{From: 0, Len: 0}, 4096) {
		t.Fatal("零长度不应通过")
	}
	if !Overlap(Range{From: 0, Len: 100}, Range{From: 50, Len: 100}) {
		t.Fatal("应判重叠")
	}
	if Overlap(Range{From: 0, Len: 10}, Range{From: 10, Len: 10}) {
		t.Fatal("相邻不应重叠")
	}
}
