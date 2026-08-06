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
