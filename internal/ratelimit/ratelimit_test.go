package ratelimit

import "testing"

func TestRatelimit(t *testing.T) {
	l := Limit{IOPS: 100, Burst: 20}
	if !Allow(l, 119) {
		t.Fatal("额度内应允许")
	}
	if Allow(l, 120) {
		t.Fatal("达上限应拒绝")
	}
	if Headroom(l, 100) != 20 {
		t.Fatalf("剩余应为 20：%d", Headroom(l, 100))
	}
	if Allow(Limit{IOPS: 0}, 0) {
		t.Fatal("非法限速应拒绝")
	}
}
