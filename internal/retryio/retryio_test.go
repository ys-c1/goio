package retryio

import "testing"

func TestRetryio(t *testing.T) {
	if Next(Attempt{N: 1}) != 10 {
		t.Fatalf("首次退避应为 10：%d", Next(Attempt{N: 1}))
	}
	if Next(Attempt{N: 3}) != 40 {
		t.Fatalf("第三次退避应为 40：%d", Next(Attempt{N: 3}))
	}
	if Next(Attempt{N: 20}) != 1000 {
		t.Fatal("应封顶 1000")
	}
	if !Exhausted(Attempt{N: 5}, 5) {
		t.Fatal("应判耗尽")
	}
	if !Exhausted(Attempt{N: 1}, 0) {
		t.Fatal("次数非法应判耗尽")
	}
}
