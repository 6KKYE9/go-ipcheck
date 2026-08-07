package main

import (
	"crypto/rand"
	"encoding/json"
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
	// 随机生成一个主机部分。用 big.Int 做移位，避免 hostBits≥62 时 int64 溢出
	var host int64
	if hostBits >= 62 {
		host = 1
	} else {
		maxHost := new(big.Int).Lsh(big.NewInt(1), uint(hostBits))
		maxHost.Sub(maxHost, big.NewInt(1))
		n, err := rand.Int(rand.Reader, maxHost)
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

// listCIDR 列出网段内的 IP，最多 limit 个（limit<=0 表示全部）
func listCIDR(cidrStr string, limit int) ([]string, error) {
	_, ipnet, err := net.ParseCIDR(cidrStr)
	if err != nil {
		return nil, err
	}
	ones, bits := ipnet.Mask.Size()
	// 先把网络地址转成 big.Int
	ip := ipnet.IP.To4()
	if ip == nil {
		ip = ipnet.IP.To16()
	}
	start := new(big.Int)
	start.SetBytes(ip)
	end := new(big.Int)
	end.SetBytes(ip)
	// 加上主机部分位宽
	hostBits := bits - ones
	size := new(big.Int).Lsh(big.NewInt(1), uint(hostBits))
	end.Add(end, size).Sub(end, big.NewInt(1))

	var out []string
	cur := new(big.Int).Set(start)
	// 用 4 或 16 字节长度还原成 IP
	width := len(ip)
	for cur.Cmp(end) <= 0 {
		b := cur.Bytes()
		if len(b) < width {
			pad := make([]byte, width-len(b))
			b = append(pad, b...)
		}
		out = append(out, net.IP(b).String())
		if limit > 0 && len(out) >= limit {
			break
		}
		cur.Add(cur, big.NewInt(1))
	}
	return out, nil
}

func main() {
	cidr := flag.String("net", "", "额外要判断的网段，例如 192.168.1.0/24")
	ver := flag.Bool("v", false, "顺便显示 IP 版本（4 或 6）")
	gen := flag.String("gen", "", "在某个私网段里随机生成一个 IP，比如 -gen 192.168.0.0/16")
	list := flag.String("list", "", "列出某个网段内的 IP，比如 -list 192.168.0.0/30")
	listN := flag.Int("n", 0, "和 -list 配合，最多列出多少个（0 表示全部）")
	jsonOut := flag.Bool("json", false, "用 JSON 输出（用于 -list 或单 IP 判断）")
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

	if *list != "" {
		ips, err := listCIDR(*list, *listN)
		if err != nil {
			fmt.Fprintf(os.Stderr, "网段不对: %v\n", err)
			os.Exit(1)
		}
		if *jsonOut {
			out, _ := jsonMarshal(ips)
			fmt.Println(out)
			return
		}
		for _, ip := range ips {
			fmt.Println(ip)
		}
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
			if *jsonOut {
				out, _ := jsonMarshal(map[string]interface{}{"ip": ipStr, "cidr": cidrStr, "inside": in})
				fmt.Println(out)
				continue
			}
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
		if *jsonOut {
			out, _ := jsonMarshal(map[string]interface{}{"ip": a, "private": in, "version": ipVersion(ip)})
			fmt.Println(out)
			continue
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

// jsonMarshal 统一用缩进输出
func jsonMarshal(v interface{}) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}
