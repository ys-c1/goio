package mq

import "testing"

func TestMq(t *testing.T) {
	q, ok := Queues(10, 3)
	if !ok || Skew(q) > 1 {
		t.Fatalf("分配不均：%v", q)
	}
	if _, ok := Queues(1, 0); ok {
		t.Fatal("零队列应返回 false")
	}
	if Skew(nil) != 0 {
		t.Fatal("空集合应为 0")
	}
}
