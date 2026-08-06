package main

import (
	"flag"
	"fmt"
	"net"
	"os"
)

// 判断是不是常见的私网/保留地址
func isPrivate(ip net.IP) bool {
	if ip4 := ip.To4(); ip4 != nil {
		// 10.0.0.0/8、172.16.0.0/12、192.168.0.0/16、127.0.0.0/8 回环
		private := []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "127.0.0.0/8", "169.254.0.0/16"}
		for _, c := range private {
			_, netw, _ := net.ParseCIDR(c)
			if netw.Contains(ip4) {
				return true
			}
		}
		return false
	}
	return false
}

func main() {
	cidr := flag.String("net", "", "额外要判断的网段，例如 192.168.1.0/24")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "用法: go-ipcheck 8.8.8.8 192.168.1.1 或带 -net 192.168.0.0/16")
		os.Exit(2)
	}
	var extra *net.IPNet
	if *cidr != "" {
		_, extra, _ = net.ParseCIDR(*cidr)
	}
	for _, a := range args {
		ip := net.ParseIP(a)
		if ip == nil {
			fmt.Printf("%s: 不是合法 IP\n", a)
			continue
		}
		in := isPrivate(ip)
		if extra != nil && extra.Contains(ip) {
			in = true
		}
		if in {
			fmt.Printf("%s: 内网/保留地址\n", a)
		} else {
			fmt.Printf("%s: 公网地址\n", a)
		}
	}
}
