package part

import "testing"

func TestPart(t *testing.T) {
	if !Valid(Partition{Start: 0, End: 100}) {
		t.Fatal("应合法")
	}
	if Valid(Partition{Start: 100, End: 100}) {
		t.Fatal("零长度应不合法")
	}
	if Valid(Partition{Start: -1, End: 10}) {
		t.Fatal("负起点应不合法")
	}
	if !Overlaps(Partition{0, 100}, Partition{50, 150}) {
		t.Fatal("应重叠")
	}
	if Overlaps(Partition{0, 50}, Partition{50, 100}) {
		t.Fatal("相接不应重叠")
	}
}
