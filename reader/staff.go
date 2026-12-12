package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"
)

type StaffChange struct{ Name, NewName string }

func (d Data) cardHash(uid []byte) string {
	mac := hmac.New(sha256.New, d.Salt)
	mac.Write(uid)
	return fmt.Sprintf("%x", mac.Sum(nil))
}

// Original employee keys stay stable, even when the physical card changes.
func (d Data) owner(hash string) string {
	if k, ok := d.Bindings[hash]; ok {
		return k
	}
	if d.Names[hash] != "" {
		return hash
	}
	return ""
}
func (d Data) find(name string) string {
	for k, n := range d.Names {
		if name == n {
			return k
		}
	}
	return ""
}
func (d Data) status(key string) string {
	if d.Status[key] == "" {
		return "有効"
	}
	return d.Status[key]
}
func (t *Terminal) staff(ctx context.Context, op string, q StaffChange) error {
	var uid []byte
	if op == "register" || op == "replace" {
		if !t.readerLock.TryLock() {
			return errors.New("読み取り中です")
		}
		defer t.readerLock.Unlock()
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		id, err := t.scan(ctx)
		if err != nil {
			return err
		}
		if len(id) == 0 || ctx.Err() != nil || !time.Now().Before(t.admin.expires) {
			return errors.New("時間切れです。再度お試しください")
		}
		uid = id
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if op == "register" {
		result := t.process(Request{Name: q.NewName}, uid)
		if result.Error != "" {
			return errors.New(result.Error)
		}
		return nil
	}
	d := t.data
	key := d.find(q.Name)
	if key == "" {
		return errors.New("社員が見つかりません")
	}
	d.Status = maps.Clone(d.Status)
	if d.Status == nil {
		d.Status = map[string]string{}
	}
	switch op {
	case "rename":
		name := strings.TrimSpace(q.NewName)
		if name == "" || len([]rune(name)) > 32 || d.find(name) != "" {
			return errors.New("重複しない名前を32文字以内で入力してください")
		}
		d.Names = maps.Clone(d.Names)
		d.Names[key] = name
	case "lost":
		if d.Status[key] == "退職" {
			return errors.New("退職済みです")
		}
		d.Status[key] = "紛失"
	case "retire":
		d.Status[key] = "退職"
	case "resume":
		delete(d.Status, key)
	case "replace":
		if d.Status[key] == "退職" {
			return errors.New("先に復職してください")
		}
		hash := d.cardHash(uid)
		if _, used := d.Bindings[hash]; used || d.Names[hash] != "" {
			return errors.New("登録済みまたは失効済みのカードです")
		}
		d.Bindings = maps.Clone(d.Bindings)
		if d.Bindings == nil {
			d.Bindings = map[string]string{}
		}
		d.Bindings[key] = ""
		for h, k := range d.Bindings {
			if k == key {
				d.Bindings[h] = ""
			}
		}
		d.Bindings[hash] = key
		delete(d.Status, key)
	default:
		return errors.New("操作を確認してください")
	}
	return t.commit(d)
}
