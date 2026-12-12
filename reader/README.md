# Dakoku RC-S300 読み取りテスト / 读卡测试

Windows 11 x64。解压后双击 Dakoku-Check.exe，看到 OK 1 后放一张卡，保持不动。只需反馈 OK 2 或 E 开头的错误。程序未签名，不要关闭系统安全功能。无需管理员权限。不会联网、保存编号、写卡或打卡。

- OK 1：Windows PC/SC 已列出匹配的 Sony 读卡器。
- OK 2：同一次贴卡两次读到相同编号。不能证明跨次刷卡编号稳定或唯一。
- E1：检查 Windows Smart Card 服务。
- E2/E3：检查 USB 连接、设备管理器和 Windows 更新。需要时从 Sony 日本官网下载对应型号的 NFCポートソフトウェア。多台 Sony 设备时只保留一台。
- E4–E8：关闭其他读卡软件，换一张已知兼容的卡交叉测试。确认空白卡频率和规格，125 kHz 不兼容。
- ソニー公式案内 https://www.sony.co.jp/Products/felica/consumer/download/felicaportsoftware.html

Build from reader/ with Go 1.24+ on Linux:

    go test ./...
    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o Dakoku-Check.exe .

新版 Dakoku-Retap.exe 读到 OK 2 后请移开卡片，待提示再放回同一张卡。OK 3 表示两次独立贴卡编号一致。E9 是读卡器错误，E10 未检测到移开，E11 重刷编号不一致。仅在内存中比较，不显示编号。

## Windows 11 本机打卡试用版

使用说明见 [TRIAL.txt](TRIAL.txt)。在仓库根目录安装 npm 依赖后执行：

    node scripts/terminal.cjs
    cd reader
    go test ./...
    GOOS=windows GOARCH=amd64 go vet -tags terminal ./...
    GOOS=windows GOARCH=amd64 go build -trimpath -tags terminal -ldflags="-s -w" -o Dakoku-Trial.exe .
    zip ../public/Dakoku-Trial.zip Dakoku-Trial.exe TRIAL.txt

未使用 terminal 标签时仍构建重刷诊断。试用版不依赖 Next 服务，内嵌日文界面，只监听 127.0.0.1:34672，POST /tap 检查 Host、Origin 和 JSON。每个请求独占读卡器最多等待 20 秒。卡片预先放置时要求先拿开。登记和考勤分开操作，卡标识用本地密钥做 HMAC，密钥与数据同文件，未加密。正式使用前需管理员鉴权、备份和审计，不能将卡编号用作强身份凭证。

## 管理者

从打卡页右上角进入。首次设置 6 位 PIN（PBKDF2-SHA256，随机盐，600000 次，独立 trial.json.admin 文件）。独占登录，5 分钟自动退出。连续 5 次失败暂停 1 分钟。仅提供只读查询，卡片登记仍在打卡页。需在共享终端交付前先由管理员设置 PIN。管理页面不返回卡摘要。查询过去日期使用当前登记名单，未记录登记日期。若忘记 PIN，试用版没有自助找回功能。
