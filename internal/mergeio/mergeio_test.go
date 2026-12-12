package mergeio

import "testing"

func TestMergeio(t *testing.T) {
	rs := []Req{{Size: 4}, {Size: 4}, {Size: 4}}
	if Merged(rs, 8) != 2 {
		t.Fatalf("合并后应为 2：%d", Merged(rs, 8))
	}
	if Saved(rs, 8) != 1 {
		t.Fatalf("节省应为 1：%d", Saved(rs, 8))
	}
	if Merged(rs, 0) != 3 {
		t.Fatal("上限非法应原样返回")
	}
	if Saved(rs, 100) != 2 {
		t.Fatalf("全合并应省 2：%d", Saved(rs, 100))
	}
}
