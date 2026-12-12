package serialize

import "testing"

func TestSerialize(t *testing.T) {
	if !Conflict(Op{Block: 1, Start: 0}, Op{Block: 1, Start: 1}) {
		t.Fatal("同块不同起点应冲突")
	}
	if Conflict(Op{Block: 1, Start: 0}, Op{Block: 2, Start: 1}) {
		t.Fatal("不同块不应冲突")
	}
	ops := []Op{{Block: 1, Start: 0}, {Block: 1, Start: 1}, {Block: 2, Start: 0}}
	if Conflicts(ops) != 1 {
		t.Fatalf("冲突应为 1：%d", Conflicts(ops))
	}
	if Conflicts(nil) != 0 {
		t.Fatal("空集合应为 0")
	}
}
