package sched

import "testing"

func TestSched(t *testing.T) {
	if !Ordered([]Req{{Block: 1}, {Block: 5}}) {
		t.Fatal("应判有序")
	}
	if Ordered([]Req{{Block: 5}, {Block: 1}}) {
		t.Fatal("不应判有序")
	}
	if !Mergeable(Req{Block: 1, Seq: true}, Req{Block: 2, Seq: true}) {
		t.Fatal("相邻顺序块应可合并")
	}
	if Mergeable(Req{Block: 1, Seq: true}, Req{Block: 3, Seq: true}) {
		t.Fatal("不连续不应合并")
	}
}
