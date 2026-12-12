package main

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCorrect(t *testing.T) {
	now := time.Date(2026, 12, 12, 20, 0, 0, 0, jst)
	path := filepath.Join(t.TempDir(), "trial.json")
	d, _ := load(path)
	d.Names["a"] = "A"
	d.Records = []Punch{{"a", 0, now.Add(-11 * time.Hour)}, {"b", 0, now.Add(-10 * time.Hour)}, {"a", 1, now.Add(-time.Hour)}}
	term := Terminal{data: d, path: path, host: "127.0.0.1:34672"}
	i := 0
	q := Edit{Index: &i, Date: "2026-12-12", Time: "08:30", Reason: "入力確認"}
	r := httptest.NewRequest("POST", "http://"+term.host+"/admin", strings.NewReader(`{"Op":"correct","Index":0}`))
	r.Header.Set("Origin", "http://"+term.host)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	term.handler(nil)(w, r)
	if w.Code != 401 {
		t.Fatal("unauthorized")
	}
	for _, v := range []string{"09:00", "19:00", "19:30", "21:00", "wrong"} {
		bad := q
		bad.Time = v
		if term.correct(bad, now) == nil {
			t.Fatal(v)
		}
	}
	blank := q
	blank.Reason = " "
	if term.correct(blank, now) == nil {
		t.Fatal("blank reason")
	}
	term.path = filepath.Join(path, "missing")
	if term.correct(q, now) == nil || !term.data.Records[0].At.Equal(now.Add(-11*time.Hour)) {
		t.Fatal("failed save changed data")
	}
	term.path = path
	if err := term.correct(q, now); err != nil {
		t.Fatal(err)
	}
	q.Time = "08:45"
	if term.correct(q, now) == nil {
		t.Fatal("stale edit")
	}
	q.Revision = 1
	q.Date = "2026-12-11"
	if err := term.correct(q, now); err != nil {
		t.Fatal(err)
	}
	saved, err := load(path)
	if err != nil || len(saved.Corrections) != 2 || saved.Corrections[0].Before.Hour() != 9 || saved.Records[0].At.Day() != 11 || saved.Records[1].At.Hour() != 10 {
		t.Fatal("audit or persistence")
	}
}
