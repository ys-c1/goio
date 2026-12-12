package depth

import "testing"

func TestDepth(t *testing.T) {
	s := State{Depth: 64, Max: 64}
	if !s.Full() {
		t.Fatal("满深度应判满")
	}
	if s.Pressure() != 1 {
		t.Fatalf("占用率应为 1：%v", s.Pressure())
	}
	if (State{Depth: 1, Max: 0}).Full() {
		t.Fatal("上限非法不应判满")
	}
	if (State{Depth: 32, Max: 64}).Pressure() != 0.5 {
		t.Fatal("占用率应为 0.5")
	}
}
