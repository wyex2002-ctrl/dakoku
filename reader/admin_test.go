package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOverview(t *testing.T) {
	now := time.Date(2026, 12, 12, 0, 1, 0, 0, jst)
	yesterday := now.Add(-2 * time.Minute).UTC()
	d := Data{Names: map[string]string{"a": "A", "b": "B", "c": "C", "d": "D"}, Records: []Punch{{"a", 0, yesterday}, {"b", 1, yesterday}, {"a", 2, now}, {"c", 0, now}, {"c", 1, now}}}
	r := summary(d, "", now)
	if len(r.People) != 4 || r.People[0].State != "休憩中" || len(r.People[0].Events) != 1 || r.People[1].State != "未打刻" || r.People[2].State != "退勤済み" || r.People[3].State != "未打刻" {
		t.Fatal(r)
	}
	if summary(d, "2026-12-11", now).People[0].State != "勤務中" {
		t.Fatal("wrong historical state")
	}
	d.Records = d.Records[:1]
	if summary(d, "", now).People[0].State != "勤務中" {
		t.Fatal("overnight")
	}
}
func TestAdmin(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trial.json")
	d, _ := load(path)
	d.Names["private-key"] = "Test User"
	if err := save(path, d); err != nil {
		t.Fatal(err)
	}
	original, _ := os.ReadFile(path)
	term := Terminal{path: path, host: "127.0.0.1:34672", data: d}
	call := func(op, pin, token string, status int) string {
		data, _ := json.Marshal(map[string]string{"op": op, "pin": pin, "token": token})
		r := httptest.NewRequest("POST", "http://"+term.host+"/admin", strings.NewReader(string(data)))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "http://"+term.host)
		w := httptest.NewRecorder()
		term.handler(nil)(w, r)
		if w.Code != status {
			t.Fatalf("%s: %d", op, w.Code)
		}
		return w.Body.String()
	}
	call("report", "", "", 401)
	call("setup", "123", "", 400)
	call("setup", "283749", "", 200)
	call("setup", "283749", "", 409)
	call("login", "111111", "", 401)
	var response struct{ Token string }
	json.Unmarshal([]byte(call("login", "283749", "", 200)), &response)
	token := response.Token
	report := call("report", "", token, 200)
	if strings.Contains(report, "private-key") || !strings.Contains(report, "Test User") {
		t.Fatal("unexpected report")
	}
	call("logout", "", token, 200)
	call("report", "", token, 401)
	after, _ := os.ReadFile(path)
	if string(original) != string(after) {
		t.Fatal("changed original data")
	}
}
