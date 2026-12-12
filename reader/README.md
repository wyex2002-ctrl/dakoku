# Dakoku RC-S300 読み取りテスト / 读卡测试

Windows 11 x64。解压后双击 Dakoku-Check.exe，看到 OK 1 后放一张卡，保持不动。只需反馈 OK 2 或 E 开头的错误。程序未签名，不要关闭系统安全功能。无需管理员权限。不会联网、保存编号、写卡或打卡。

- OK 1：Windows PC/SC 已列出匹配的 Sony 读卡器。
- OK 2：同一次贴卡两次读到相同编号。不能证明跨次刷卡编号稳定或唯一。
- E1：检查 Windows Smart Card 服务。
- E2/E3：检查 USB 连接、设备管理器和 Windows 更新。需要时从 Sony 日本官网下载对应型号的 NFCポートソフトウェア。多台 Sony 设备时只保留一台。
- E4–E8：关闭其他读卡软件，换一张已知兼容的卡交叉测试。确认空白卡频率和规格，125 kHz 不兼容。
- ソニー公式案内 https://www.sony.co.jp/Products/felica/consumer/download/felicaportsoftware.html

Build from reader/ with Go 1.23+ on Linux:

    go test ./...
    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o Dakoku-Check.exe .

新版 Dakoku-Retap.exe 读到 OK 2 后请移开卡片，待提示再放回同一张卡。OK 3 表示两次独立贴卡编号一致。E9 是读卡器错误，E10 未检测到移开，E11 重刷编号不一致。仅在内存中比较，不显示编号。
