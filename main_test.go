package main

import (
	"net"
	"testing"
)

func TestIsPrivate(t *testing.T) {
	cases := []struct {
		ip   string
		want bool
	}{
		{"192.168.1.1", true},
		{"10.0.0.5", true},
		{"172.16.3.4", true},
		{"127.0.0.1", true},
		{"100.64.0.1", true},
		{"8.8.8.8", false},
		{"1.1.1.1", false},
	}
	for _, c := range cases {
		if got := isPrivate(net.ParseIP(c.ip)); got != c.want {
			t.Fatalf("isPrivate(%s)=%v 想要 %v", c.ip, got, c.want)
		}
	}
}

func TestIsPrivateInvalid(t *testing.T) {
	if isPrivate(net.ParseIP("这不是ip")) {
		t.Fatal("非法 IP 不应判为内网")
	}
}

func TestIpVersion(t *testing.T) {
	if ipVersion(net.ParseIP("8.8.8.8")) != 4 {
		t.Fatal("应是 IPv4")
	}
	if ipVersion(net.ParseIP("::1")) != 6 {
		t.Fatal("应是 IPv6")
	}
}

func TestIndexSlash(t *testing.T) {
	if indexSlash("192.168.1.1/24") != 11 {
		t.Fatalf("没找到斜杠位置")
	}
	if indexSlash("8.8.8.8") != -1 {
		t.Fatalf("没有斜杠应返回 -1")
	}
}

func TestRandomInCIDR(t *testing.T) {
	for i := 0; i < 50; i++ {
		ip, err := randomInCIDR("192.168.0.0/16")
		if err != nil {
			t.Fatal(err)
		}
		parsed := net.ParseIP(ip)
		if parsed == nil {
			t.Fatalf("生成的不是合法 IP: %s", ip)
		}
		_, subnet, _ := net.ParseCIDR("192.168.0.0/16")
		if !subnet.Contains(parsed) {
			t.Fatalf("生成的 %s 不在网段内", ip)
		}
	}
}

func TestListCIDRSmall(t *testing.T) {
	// /30 有 4 个地址，全列出来
	ips, err := listCIDR("192.168.0.0/30", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) != 4 {
		t.Fatalf("/30 应列出 4 个地址，实际 %d: %#v", len(ips), ips)
	}
	if ips[0] != "192.168.0.0" || ips[3] != "192.168.0.3" {
		t.Fatalf("列出顺序不符: %#v", ips)
	}
}

func TestListCIDRLimit(t *testing.T) {
	// 限制只列前 2 个
	ips, err := listCIDR("10.0.0.0/29", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) != 2 {
		t.Fatalf("限制后应为 2 个，实际 %d", len(ips))
	}
	if ips[0] != "10.0.0.0" {
		t.Fatalf("首个地址应是网络地址: %s", ips[0])
	}
}
