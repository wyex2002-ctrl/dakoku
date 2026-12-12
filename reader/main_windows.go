package main

import (
	"bytes"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

func main() {
	fmt.Println("Dakoku | RC-S300 読み取りテスト / 读卡测试")
	fmt.Println("書き込み・通信・保存なし / 不写卡、不联网、不保存卡号")
	if err := run(); err != nil {
		fmt.Println(err)
	}
	fmt.Println("Enter キーで終了 / 按回车关闭")
	fmt.Scanln()
}

func run() error {
	var dir [512]uint16
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), uintptr(len(dir)))
	if n == 0 || n >= uintptr(len(dir)) {
		return fmt.Errorf("Windows system directory error")
	}
	dll := syscall.NewLazyDLL(syscall.UTF16ToString(dir[:]) + `\WinSCard.dll`)
	if err := dll.Load(); err != nil {
		return err
	}
	var ctx uintptr
	rc, _, _ := dll.NewProc("SCardEstablishContext").Call(0, 0, 0, uintptr(unsafe.Pointer(&ctx)))
	if rc != 0 {
		return fmt.Errorf("E1 Windows Smart Card サービス / 智能卡服务 %08X", uint32(rc))
	}
	defer dll.NewProc("SCardReleaseContext").Call(ctx)
	var buf [8192]uint16
	count := uint32(len(buf))
	rc, _, _ = dll.NewProc("SCardListReadersW").Call(ctx, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&count)))
	if rc != 0 {
		return fmt.Errorf("E2 PC/SC リーダー未検出 / 未检测到读卡器，请检查 USB 和驱动 %08X", uint32(rc))
	}
	var name string
	for _, s := range strings.Split(string(utf16.Decode(buf[:count])), "\x00") {
		if s == "" {
			continue
		}
		fmt.Println("Reader:", s)
		if sony(s) {
			if name != "" {
				return fmt.Errorf("E3 Sony リーダーを1台だけ接続 / 请只连接一台 Sony 读卡器")
			}
			name = s
		}
	}
	if name == "" {
		return fmt.Errorf("E3 Sony 未検出 / 未识别到 Sony 读卡器")
	}
	fmt.Println("OK 1  1枚だけ置いてください / 请放上一张卡，保持不动")
	reader, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	connect := dll.NewProc("SCardConnectW")
	read := func() ([]byte, error) {
		var card uintptr
		var protocol uint32
		for i := 0; i < 240; i++ {
			rc, _, _ = connect.Call(ctx, uintptr(unsafe.Pointer(reader)), 2, 3, uintptr(unsafe.Pointer(&card)), uintptr(unsafe.Pointer(&protocol)))
			if rc == 0 {
				break
			}
			if uint32(rc) != 0x8010000c && uint32(rc) != 0x80100069 {
				return nil, fmt.Errorf("E4 接続エラー / 卡片连接失败 %08X", uint32(rc))
			}
			time.Sleep(250 * time.Millisecond)
		}
		if rc != 0 {
			return nil, fmt.Errorf("E5 カード未検出 / 60 秒内未检测到卡片")
		}
		defer dll.NewProc("SCardDisconnect").Call(card, 0)
		// PC/SC GET DATA for contactless identifier only.
		cmd := [5]byte{0xff, 0xca, 0, 0, 0}
		pci := [2]uint32{protocol, 8}
		var response [258]byte
		var first []byte
		for i := 0; i < 2; i++ {
			size := uint32(len(response))
			rc, _, _ = dll.NewProc("SCardTransmit").Call(card, uintptr(unsafe.Pointer(&pci)), uintptr(unsafe.Pointer(&cmd)), uintptr(len(cmd)), 0, uintptr(unsafe.Pointer(&response)), uintptr(unsafe.Pointer(&size)))
			if rc != 0 {
				return nil, fmt.Errorf("E6 読み取りエラー / 读取失败 %08X", uint32(rc))
			}
			id, err := parseID(response[:size])
			if err != nil {
				return nil, fmt.Errorf("E7 番号取得失敗 / 无法读取编号 %w", err)
			}
			if i == 0 {
				first = bytes.Clone(id)
				time.Sleep(250 * time.Millisecond)
			} else if !bytes.Equal(first, id) {
				return nil, fmt.Errorf("E8 番号不一致 / 两次读取不一致")
			}
		}
		return first, nil
	}
	first, err := read()
	if err != nil {
		return err
	}
	fmt.Printf("OK 2  読み取り成功 / 读卡成功 (%d bytes)\n", len(first))
	fmt.Println("カードを離してください / 请拿开卡片，等下一条提示")
	empty := 0
	for i := 0; i < 240; i++ {
		time.Sleep(250 * time.Millisecond)
		var card uintptr
		var protocol uint32
		rc, _, _ = connect.Call(ctx, uintptr(unsafe.Pointer(reader)), 2, 3, uintptr(unsafe.Pointer(&card)), uintptr(unsafe.Pointer(&protocol)))
		switch uint32(rc) {
		case 0:
			dll.NewProc("SCardDisconnect").Call(card, 0)
			empty = 0
		case 0x8010000c, 0x80100069:
			empty++
		default:
			return fmt.Errorf("E9 リーダーエラー / 读卡器错误 %08X", uint32(rc))
		}
		if empty >= 3 {
			break
		}
	}
	if empty < 3 {
		return fmt.Errorf("E10 カードを離してください / 未检测到卡片移开，请重试")
	}
	fmt.Println("同じカードを置いてください / 请再放回同一张卡")
	second, err := read()
	if err != nil {
		return err
	}
	if !bytes.Equal(first, second) {
		return fmt.Errorf("E11 番号不一致 / 重刷编号不同，请确认使用同一张卡")
	}
	fmt.Println("OK 3  再確認成功 / 两次刷卡编号一致")
	return nil
}
