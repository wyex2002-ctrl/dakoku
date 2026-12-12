//go:build terminal

package main

import (
	"context"
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed terminal.html
var page []byte

//go:embed VERSION
var version string

func main() {
	if err := serve(); err != nil {
		fmt.Println(err)
		fmt.Println("Enter キーで終了")
		fmt.Scanln()
	}
}
func serve() error {
	root, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "Dakoku-Trial")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// Use local app data rather than roaming profiles.
	path := filepath.Join(dir, "trial.json")
	host := "127.0.0.1:34672"
	l, err := net.Listen("tcp4", host)
	if err != nil {
		return fmt.Errorf("起動済みかポートが使用中です / 已启动或端口被占用 %v", err)
	}
	defer l.Close()
	d, err := load(path)
	if err != nil {
		return err
	}
	t := Terminal{data: d, path: path, host: host}
	if err := t.startBackup(); err != nil {
		return err
	}
	t.scan = func(ctx context.Context) (id []byte, err error) {
		err = run(func(read func() ([]byte, error)) error { var e error; id, e = awaitTap(ctx, read); return e })
		return
	}
	url := "http://" + host + "/"
	fmt.Println("Dakoku v"+strings.TrimSpace(version)+" 試用版 / 请保留此窗口。浏览器未自动打开时请访问", url)
	fmt.Println("保存先:", path)
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), url)
	if cmd.Start() == nil {
		go cmd.Wait()
	}
	server := http.Server{Handler: t.handler(page), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 8 * time.Second, IdleTimeout: 60 * time.Second}
	return server.Serve(l)
}
