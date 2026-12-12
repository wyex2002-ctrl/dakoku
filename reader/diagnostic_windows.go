//go:build !terminal

package main

import "fmt"

func main() {
	fmt.Println("Dakoku | RC-S300 読み取りテスト / 读卡测试")
	fmt.Println("書き込み・通信・保存なし / 不写卡、不联网、不保存卡号")
	if err := run(nil); err != nil {
		fmt.Println(err)
	}
	fmt.Println("Enter キーで終了 / 按回车关闭")
	fmt.Scanln()
}
