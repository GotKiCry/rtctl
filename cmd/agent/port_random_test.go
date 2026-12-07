package main

import (
	"fmt"
	"testing"
)

func TestRandomPortRange(t *testing.T) {
	for i := 0; i < 200; i++ {
		p, err := randomPort()
		if err != nil {
			t.Fatalf("randomPort 失败: %v", err)
		}
		if p < portMin || p > portMax {
			t.Fatalf("端口越界: %d（应在 %d-%d）", p, portMin, portMax)
		}
		if portBlacklist[p] {
			t.Fatalf("命中黑名单: %d", p)
		}
	}
	fmt.Println("OK: 200 次随机全部在 10000-65535 且未命中黑名单")
}

func TestListenPort(t *testing.T) {
	cases := map[string]int{":8443": 8443, "0.0.0.0:1234": 1234, "bad": 0, "": 0}
	for in, want := range cases {
		if got := listenPort(in); got != want {
			t.Errorf("listenPort(%q) = %d, want %d", in, got, want)
		}
	}
	fmt.Println("OK: listenPort 解析正确")
}
