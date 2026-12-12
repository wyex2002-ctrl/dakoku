package main

import (
	"context"

	"crypto/rand"

	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Punch struct {
	Key    string
	Action int
	At     time.Time
}
type Data struct {
	Bindings    map[string]string
	Status      map[string]string
	Salt        []byte
	Names       map[string]string
	Records     []Punch
	Corrections []Correction `json:",omitempty"`
}
type Terminal struct {
	backupState string
	mu          sync.Mutex
	readerLock  sync.Mutex
	admin       adminAccess
	path, host  string
	data        Data
	scan        func(context.Context) ([]byte, error)
}
type Request struct {
	Action *int
	Name   string
}
type Result struct{ Name, Time, Error string }

var labels = []string{"出勤", "退勤", "休憩開始", "休憩終了"}
var jst = time.FixedZone("JST", 9*3600)

func load(path string) (Data, error) {
	var d Data
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		d.Names = map[string]string{}
		d.Salt = make([]byte, 32)
		_, err = rand.Read(d.Salt)
		return d, err
	}
	if err != nil {
		return d, err
	}
	if json.Unmarshal(b, &d) != nil || len(d.Salt) != 32 || d.Names == nil {
		return d, fmt.Errorf("データを読み込めません")
	}
	return d, nil
}
func save(path string, d Data) error {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "trial-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func (t *Terminal) process(req Request, uid []byte) Result {
	var employee string
	fail := func(s string) Result { return Result{Name: employee, Error: s} }
	hash := t.data.cardHash(uid)
	key := t.data.owner(hash)
	d := t.data
	name := d.Names[key]
	now := time.Now().In(jst)
	if req.Action == nil {
		if _, used := d.Bindings[hash]; used || name != "" || d.Names[hash] != "" {
			return fail("このカードは登録済みです")
		}
		name = strings.TrimSpace(req.Name)
		if name == "" || len([]rune(name)) > 32 {
			return fail("名前を確認してください")
		}
		d.Names = make(map[string]string)
		for k, v := range t.data.Names {
			if v == name {
				return fail("同じ名前が登録済みです")
			}
			d.Names[k] = v
		}
		d.Names[hash] = name
	} else {
		if name == "" {
			return fail("未登録のカードです")
		}
		if d.Status[key] != "" {
			return fail("このカードは利用停止中です")
		}
		employee = name
		a := *req.Action
		last := 1
		for i := len(d.Records) - 1; i >= 0; i-- {
			if d.Records[i].Key == key {
				last = d.Records[i].Action
				break
			}
		}
		switch last {
		case 1:
			if a != 0 {
				return fail("先に出勤してください")
			}
		case 2:
			if a != 3 {
				return fail("先に休憩終了を押してください")
			}
		default:
			if a != 1 && a != 2 {
				return fail("勤務中です。退勤または休憩開始を選んでください")
			}
		}
		d.Records = append(d.Records, Punch{key, a, now})
	}
	if t.commit(d) != nil {
		return fail("保存できません。記録されていません")
	}
	return Result{Name: name, Time: now.Format("15:04:05")}
}
func awaitTap(ctx context.Context, read func() ([]byte, error)) ([]byte, error) {
	// An existing card must be lifted before arming a new operation.
	id, err := read()
	if err != nil {
		return nil, err
	}
	if len(id) > 0 {
		return nil, fmt.Errorf("カードを離して、もう一度ボタンを押してください")
	}
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("時間切れです。もう一度押してください")
		case <-tick.C:
			id, err = read()
			if err != nil || len(id) > 0 {
				return id, err
			}
		}
	}
}
func (t *Terminal) handler(page []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		if r.Host != t.host {
			http.Error(w, "host", 403)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.Method != "POST" || (r.URL.Path != "/tap" && r.URL.Path != "/admin") || r.Header.Get("Origin") != "http://"+t.host || r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "禁止", 403)
			return
		}
		if r.URL.Path == "/admin" {
			t.adminRequest(w, r)
			return
		}
		var req Request
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil || req.Action == nil || *req.Action < 0 || *req.Action >= len(labels) || req.Name != "" {
			http.Error(w, "invalid", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		reply := json.NewEncoder(w)
		if !t.readerLock.TryLock() {
			reply.Encode(Result{Error: "別の画面で読み取り中です"})
			return
		}
		defer t.readerLock.Unlock()
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		id, err := t.scan(ctx)
		if err != nil {
			reply.Encode(Result{Error: err.Error()})
			return
		}
		if len(id) == 0 || ctx.Err() != nil {
			reply.Encode(Result{Error: "時間切れです"})
			return
		}
		t.mu.Lock()
		defer t.mu.Unlock()
		reply.Encode(t.process(req, id))
	}
}
