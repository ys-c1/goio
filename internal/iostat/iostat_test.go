package iostat

import "testing"

func TestIostat(t *testing.T) {
	s := Stat{Bytes: 1048576, Elapsed: 1000, Ops: 100}
	if MBps(s) != 1 {
		t.Fatalf("吞吐应为 1MB/s：%v", MBps(s))
	}
	if IOPS(s) != 100 {
		t.Fatalf("IOPS 应为 100：%v", IOPS(s))
	}
	if MBps(Stat{}) != 0 || IOPS(Stat{}) != 0 {
		t.Fatal("零值应为 0")
	}
}
