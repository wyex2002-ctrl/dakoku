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

    bash scripts/package-windows.sh

版本号取自 reader/VERSION。发布新包前递增版本号，生成 public/Dakoku-vX.Y.Z.zip，解压后的程序与页面显示相同版本。

未使用 terminal 标签时仍构建重刷诊断。试用版不依赖 Next 服务，内嵌日文界面，只监听 127.0.0.1:34672，POST /tap 检查 Host、Origin 和 JSON。每个请求独占读卡器最多等待 20 秒。卡片预先放置时要求先拿开。登记和考勤分开操作，卡标识用本地密钥做 HMAC，密钥与数据同文件，未加密。正式使用前需完善独立管理账户和审计，不能将卡编号用作强身份凭证。

## 管理者

从打卡页右上角进入。首次设置 6 位 PIN（PBKDF2-SHA256，随机盐，600000 次，独立 trial.json.admin 文件）。独占登录，5 分钟自动退出。连续 5 次失败暂停 1 分钟。可登记和更换卡片、维护员工、补打、修正、汇总和导出。需在共享终端交付前先由管理员设置 PIN。常规报表不返回卡摘要，完整备份含敏感照合信息。查询过去日期使用当前登记名单，未记录登记日期。若忘记 PIN，试用版没有自助找回功能。

## v0.2.0 打刻修正

管理者登录后点具体打刻的「修正」，选择日本日期、时刻，填入理由后点击「修正を保存」。已修正的记录可从「修正済み・履歴」查看原值和修正历史。仅修正已有事件，不可新增或删除。时间不能晚于现在或越过同一员工的相邻打刻。继续沿用 trial.json，建议先关闭程序并备份整个数据目录。更新后不要再用旧版写入，它不识别 Corrections 字段，可能清除修正历史。历史用共享管理员身份，尚未引入个人管理员账号。

云端打包后访问 /update.html。浏览器可用时按版本另存 EXE，也提供 ZIP。下载文件和版本清单为构建产物，未纳入 Git。需部署 Windows 文件后再启动预览服务。如已生成压缩包，可用 node scripts/publish-download.cjs 重新生成清单和 EXE。

## v0.3.0

见 [Windows 中文使用说明与恢复步骤](TRIAL.txt)。仅 Windows 本地终端包含这些管理功能。员工标识继续沿用首次登记的内部键，Bindings 将新卡摘要关联到原员工，空映射表示永久作废。挂失和离职通过 Status 停用。注册、换卡、报表和备份均校验会话。补打插入时同步移动 Corrections 索引并更新修订计数。月报只统计已闭合的班次，Excel 使用 Excelize，时长为 Excel 数值。日语语音仅播放通用提示。试用版本使用一个共享管理员 PIN，未提供独立操作员身份、工资计算和防篡改审计。
