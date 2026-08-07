判断一个 IP 是不是内网或保留地址（10/172.16/192.168/127 这些），也能额外带一个 -net 网段一起判断。

用法：
  go-ipcheck 192.168.1.1 8.8.8.8
  go-ipcheck -net 192.168.0.0/16 192.168.5.5
  go-ipcheck -v 8.8.8.8                 # 顺便显示 IP 版本
  go-ipcheck -gen 192.168.0.0/16        # 在该网段内随机生成一个 IP
  go-ipcheck -list 192.168.0.0/30       # 列出网段内所有 IP
  go-ipcheck -list 10.0.0.0/24 -n 5     # 只列前 5 个
  go-ipcheck -json 8.8.8.8              # 用 JSON 输出
  go-ipcheck 192.168.1.5/24             # 直接判断某个 IP 是否落在给定网段内

参数：
  -net 网段   额外要判断的网段，例如 192.168.1.0/24
  -v          顺便显示 IP 版本（4 或 6）
  -gen 网段   在某个网段里随机生成一个 IP
  -list 网段  列出该网段内的 IP（-n 限制数量）
  -n N        和 -list 配合，最多列出 N 个（0 表示全部）
  -json       用 JSON 输出

测试：
  go test
