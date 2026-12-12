package main

import (
	"context"
	"fmt"
	"github.com/xuri/excelize/v2"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) *Terminal {
	t.Helper()
	path := filepath.Join(t.TempDir(), "trial.json")
	d, err := load(path)
	if err != nil {
		t.Fatal(err)
	}
	term := &Terminal{path: path, host: "127.0.0.1:34672", data: d}
	term.admin.expires = time.Now().Add(time.Minute)
	return term
}
func TestStaff(t *testing.T) {
	term := fixture(t)
	card := "one"
	term.scan = func(context.Context) ([]byte, error) { return []byte(card), nil }
	staff := func(op, name, next string) {
		t.Helper()
		if err := term.staff(context.Background(), op, StaffChange{name, next}); err != nil {
			t.Fatal(err)
		}
	}
	punch := func(a int, wantOK bool) {
		t.Helper()
		got := term.process(Request{Action: &a}, []byte(card))
		if (got.Error == "") != wantOK {
			t.Fatal(card, a, got)
		}
	}
	staff("register", "", "A")
	punch(0, true)
	staff("rename", "A", "B")
	staff("lost", "B", "")
	punch(1, false)
	card = "two"
	staff("replace", "B", "")
	punch(1, true)
	card = "one"
	punch(0, false)
	if term.process(Request{Name: "C"}, []byte(card)).Error == "" {
		t.Fatal("revoked card")
	}
	card = "two"
	staff("retire", "B", "")
	punch(0, false)
	staff("resume", "B", "")
	punch(0, true)
	card = "three"
	staff("replace", "B", "")
	card = "two"
	punch(1, false)
	d, err := load(term.path)
	if err != nil || d.Names[d.owner(d.cardHash([]byte("three")))] != "B" || d.Records[0].Key != d.Records[2].Key {
		t.Fatal("lost identity")
	}
}
func TestNoPublicRegistration(t *testing.T) {
	term := fixture(t)
	for _, path := range []string{"/tap", "/admin"} {
		for _, op := range []string{"register", "replace", "add", "backup", "excel", "month", "rename", "retire", "lost"} {
			body := fmt.Sprintf(`{"Op":"%s","Name":"Test"}`, op)
			req := httptest.NewRequest("POST", "http://"+term.host+path, strings.NewReader(body))
			req.Header.Set("Origin", "http://"+term.host)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			term.handler(nil)(w, req)
			if w.Code < 400 {
				t.Fatal("public", op)
			}
		}
	}
}
func TestAttendance(t *testing.T) {
	term := fixture(t)
	term.data.Names["a"] = "=A1"
	now := time.Date(2026, 12, 12, 19, 0, 0, 0, jst)
	item := func(a int, d, h string) ExtraPunch { return ExtraPunch{&a, "2026-" + d, h} }
	add := func(items ...ExtraPunch) {
		t.Helper()
		if err := term.add("=A1", "追記", items, now); err != nil {
			t.Fatal(err)
		}
	}
	add(item(0, "11-30", "22:00"), item(1, "12-01", "06:00"))
	add(item(2, "11-30", "23:50"), item(3, "12-01", "00:20"))
	if term.data.Corrections[1].Index != 3 {
		t.Fatal("shifted history")
	}
	if err := term.add("=A1", "invalid", []ExtraPunch{item(1, "12-01", "03:00")}, now); err == nil {
		t.Fatal("invalid order")
	}
	add(item(0, "12-01", "09:00"), item(1, "12-01", "18:00"))
	add(item(2, "12-01", "12:00"), item(3, "12-01", "13:00"))
	add(item(0, "12-01", "19:00"), item(1, "12-01", "20:30"))
	add(item(0, "12-12", "06:00"), item(2, "12-12", "12:00"))
	if !strings.Contains(notices(term.data, now)["a"], "休憩終了") || !strings.Contains(notices(term.data, now)["a"], "退勤") {
		t.Fatal("missing notice")
	}
	if monthly(term.data, "2026-11").People[0].Work != "07:30:00" {
		t.Fatal("overnight")
	}
	m := monthly(term.data, "2026-12")
	p := m.People[0]
	if p.Days != 1 || p.Work != "09:30:00" || p.Pending != 1 || p.Break != "01:00:00" {
		t.Fatal(p)
	}
	b, err := workbook(m)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(b)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if v, _ := f.GetCellFormula("月次集計", "B2"); v != "" {
		t.Fatal("formula")
	}
	if v, _ := f.GetCellValue("月次集計", "D2"); v != "9:30:00" && v != "09:30:00" {
		t.Fatal(v)
	}
	add(item(3, "12-12", "13:00"), item(1, "12-12", "15:00"))
	if len(notices(term.data, now)) != 0 {
		t.Fatal("resolved notice still present")
	}
}
func TestBackups(t *testing.T) {
	term := fixture(t)
	term.data.Names["old"] = "A"
	if err := save(term.path, term.data); err != nil {
		t.Fatal(err)
	}
	if err := term.startBackup(); err != nil {
		t.Fatal(err)
	}
	if err := term.staff(context.Background(), "rename", StaffChange{"A", "B"}); err != nil {
		t.Fatal(err)
	}
	old, err := load(term.path + ".pre-v0.3.0")
	if err != nil || old.Names["old"] != "A" {
		t.Fatal("original")
	}
	files, _ := filepath.Glob(filepath.Join(filepath.Dir(term.path), "backups", "*.json"))
	if len(files) != 1 {
		t.Fatal(files)
	}
	b, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	restore := filepath.Join(t.TempDir(), "trial.json")
	if err = os.WriteFile(restore, b, 0600); err != nil {
		t.Fatal(err)
	}
	d, err := load(restore)
	if err != nil || d.Names["old"] != "B" {
		t.Fatal("restore")
	}
}
