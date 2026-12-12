package prio

import "testing"

func TestPrio(t *testing.T) {
	if !Serve(Req{Class: 2}, Req{Class: 0}) {
		t.Fatal("高优先级应抢占")
	}
	if Serve(Req{Class: 0}, Req{Class: 2}) {
		t.Fatal("低优先级不应抢占")
	}
	rs := []Req{{Class: 0}, {Class: 1}, {Class: 3}}
	if Higher(rs, 1) != 1 {
		t.Fatalf("更高优先级应为 1：%d", Higher(rs, 1))
	}
	if Higher(nil, 0) != 0 {
		t.Fatal("空集合应为 0")
	}
}
