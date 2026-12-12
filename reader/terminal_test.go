package main

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTrial(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trial.json")
	d, err := load(path)
	if err != nil {
		t.Fatal(err)
	}
	term := Terminal{data: d, path: path, host: "127.0.0.1:34672"}
	id := []byte("test-card")
	if term.process(Request{Name: "試験"}, id).Error != "" {
		t.Fatal("registration")
	}
	if term.process(Request{Name: "別人"}, id).Error == "" {
		t.Fatal("duplicate binding")
	}
	for _, a := range []int{0, 2, 3, 1} {
		if r := term.process(Request{Action: &a}, []byte("unknown")); r.Error == "" || r.Name != "" {
			t.Fatal("unknown")
		}
		if term.process(Request{Action: &a}, id).Error != "" {
			t.Fatal("action", a)
		}
		if r := term.process(Request{Action: &a}, id); r.Error == "" || r.Name != "試験" {
			t.Fatal("duplicate punch")
		}
	}
	saved, err := load(path)
	if err != nil || len(saved.Records) != 4 || len(saved.Names) != 1 {
		t.Fatal("persistence")
	}
	r := httptest.NewRequest("POST", "http://"+term.host+"/tap", strings.NewReader(`{"action":0}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "https://example.org")
	w := httptest.NewRecorder()
	term.handler(nil)(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestFreshTap(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	held := func() ([]byte, error) { return []byte("test"), nil }
	if _, err := awaitTap(ctx, held); err == nil {
		t.Fatal("held card accepted")
	}
	empty := true
	id, err := awaitTap(ctx, func() ([]byte, error) {
		if empty {
			empty = false
			return nil, nil
		}
		return held()
	})
	if err != nil || string(id) != "test" {
		t.Fatal("missed fresh tap")
	}
	cancel()
	if _, err = awaitTap(ctx, func() ([]byte, error) { return nil, nil }); err == nil {
		t.Fatal("ignored cancellation")
	}
}
