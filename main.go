package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"net"
	"os"
)

// 常见的私网/保留网段
var privateCIDRs = []string{
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16",
	"127.0.0.0/8", "169.254.0.0/16", "100.64.0.0/10",
}

// 判断是不是常见的私网/保留地址
func isPrivate(ip net.IP) bool {
	if ip4 := ip.To4(); ip4 != nil {
		for _, c := range privateCIDRs {
			_, netw, _ := net.ParseCIDR(c)
			if netw.Contains(ip4) {
				return true
			}
		}
		return false
	}
	return false
}

// ipVersion 返回 4 或 6，给不出就 0
func ipVersion(ip net.IP) int {
	if ip.To4() != nil {
		return 4
	}
	if ip.To16() != nil {
		return 6
	}
	return 0
}

// 在指定网段里随机挑一个 IP（不含网络地址和广播地址）
func randomInCIDR(cidr string) (string, error) {
	_, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", err
	}
	ones, bits := ipnet.Mask.Size()
	hostBits := bits - ones
	if hostBits <= 0 {
		return ipnet.IP.String(), nil
	}
	// 随机生成一个主机部分
	var host int64
	if hostBits >= 62 {
		host = 1
	} else {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(1)<<uint(hostBits)-1))
		if err != nil {
			return "", err
		}
		host = n.Int64() + 1 // 跳过网络地址
	}
	ip := make(net.IP, len(ipnet.IP))
	copy(ip, ipnet.IP)
	// 把 host 加到网络地址上
	for i := len(ip) - 1; i >= 0 && host > 0; i-- {
		v := int(ip[i]) + int(host%256)
		ip[i] = byte(v % 256)
		host = host/256 + int64(v/256)
	}
	return ip.String(), nil
}

func main() {
	cidr := flag.String("net", "", "额外要判断的网段，例如 192.168.1.0/24")
	ver := flag.Bool("v", false, "顺便显示 IP 版本（4 或 6）")
	gen := flag.String("gen", "", "在某个私网段里随机生成一个 IP，比如 -gen 192.168.0.0/16")
	flag.Parse()

	if *gen != "" {
		ip, err := randomInCIDR(*gen)
		if err != nil {
			fmt.Fprintf(os.Stderr, "生成失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(ip)
		return
	}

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
		// 支持 192.168.1.5/24 这种写法，直接判断归属
		if i := indexSlash(a); i >= 0 {
			ipStr := a[:i]
			cidrStr := a
			ip := net.ParseIP(ipStr)
			_, subnet, err := net.ParseCIDR(cidrStr)
			if ip == nil || err != nil {
				fmt.Printf("%s: 写法不对\n", a)
				continue
			}
			in := subnet.Contains(ip)
			if in {
				fmt.Printf("%s: 落在 %s 内\n", ipStr, cidrStr)
			} else {
				fmt.Printf("%s: 不在 %s 内\n", ipStr, cidrStr)
			}
			if *ver {
				fmt.Printf("  版本: %d\n", ipVersion(ip))
			}
			continue
		}
		ip := net.ParseIP(a)
		if ip == nil {
			fmt.Printf("%s: 不是合法 IP\n", a)
			continue
		}
		in := isPrivate(ip)
		if extra != nil && extra.Contains(ip) {
			in = true
		}
		tag := "公网地址"
		if in {
			tag = "内网/保留地址"
		}
		if *ver {
			fmt.Printf("%s: %s（版本 %d）\n", a, tag, ipVersion(ip))
		} else {
			fmt.Printf("%s: %s\n", a, tag)
		}
	}
}

func indexSlash(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == '/' {
			return i
		}
	}
	return -1
}
