package blkcache

import "testing"

func TestBlkcache(t *testing.T) {
	m := map[int]bool{1: true}
	if !Hit(m, 1) || Hit(m, 2) {
		t.Fatal("命中判断不对")
	}
	bs := []Block{{ID: 1, Hits: 5}, {ID: 2, Hits: 1}}
	i := Victim(bs)
	if i != 1 || bs[i].ID != 2 {
		t.Fatalf("应淘汰 2 号：%d", i)
	}
	if Victim(nil) != -1 {
		t.Fatal("空集合应为 -1")
	}
}
