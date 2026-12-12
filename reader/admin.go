package main

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"sync"
	"time"
)

type adminAccess struct {
	mu               sync.Mutex
	token            string
	expires, blocked time.Time
	failures         int
}
type event struct {
	Time, Action    string
	Index, Revision int
	History         []Correction
}
type employee struct {
	Name, State, Last, Status, Notice string
	Events                            []event
}
type report struct {
	Backup              string
	Today, Day, Updated string
	People              []*employee
}

func summary(d Data, day string, now time.Time) report {
	now = now.In(jst)
	today := now.Format(time.DateOnly)
	if day == "" {
		day = today
	}
	out := report{Today: today, Day: day, Updated: now.Format(time.TimeOnly), People: []*employee{}}
	flags := notices(d, now)
	index := map[string]*employee{}
	for key, name := range d.Names {
		e := &employee{Name: name, Status: d.status(key), Notice: flags[key], State: "未打刻", Events: []event{}}
		index[key] = e
		out.People = append(out.People, e)
	}
	sort.Slice(out.People, func(i, j int) bool { return out.People[i].Name < out.People[j].Name })
	history := map[int][]Correction{}
	for _, c := range d.Corrections {
		history[c.Index] = append(history[c.Index], c)
	}
	for i, p := range d.Records {
		e := index[p.Key]
		if e == nil || p.Action < 0 || p.Action >= len(labels) {
			continue
		}
		at := p.At.In(jst)
		date := at.Format(time.DateOnly)
		if date > day {
			continue
		}
		if date == day {
			e.Events = append(e.Events, event{at.Format(time.TimeOnly), labels[p.Action], i, len(d.Corrections), history[i]})
		}
		if date < day && p.Action == 1 {
			e.State = "未打刻"
			e.Last = ""
			continue
		}
		e.State = []string{"勤務中", "退勤済み", "休憩中", "勤務中"}[p.Action]
		e.Last = at.Format("01/02 15:04:05") + " " + labels[p.Action]
	}
	return out
}

var pinPattern = regexp.MustCompile("^[0-9]{6}$")

func (t *Terminal) adminRequest(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Op, Pin, Token, Day, Month string
		StaffChange
		Addition
		Edit
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&q) != nil {
		http.Error(w, "invalid", 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	reply := json.NewEncoder(w)
	fail := func(code int, msg string) { w.WriteHeader(code); reply.Encode(map[string]string{"Error": msg}) }
	a := &t.admin
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	switch q.Op {
	case "check", "setup", "login":
		path := t.path + ".admin"
		stored, err := os.ReadFile(path)
		fresh := os.IsNotExist(err)
		if !fresh && (err != nil || len(stored) != 48) {
			fail(500, "管理設定を読み込めません")
			return
		}
		if q.Op == "check" {
			reply.Encode(map[string]bool{"Setup": fresh})
			return
		}
		if fresh != (q.Op == "setup") {
			fail(409, "画面を開き直してください")
			return
		}
		if now.Before(a.blocked) {
			fail(429, "1分後にお試しください")
			return
		}
		if !pinPattern.MatchString(q.Pin) {
			fail(400, "数字6桁を入力してください")
			return
		}
		if fresh {
			stored = make([]byte, 48)
			rand.Read(stored[:16])
		}
		hash, err := pbkdf2.Key(sha256.New, q.Pin, stored[:16], 600000, 32)
		if err != nil {
			fail(500, "認証できません")
			return
		}
		if fresh {
			f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				fail(500, "設定を保存できません")
				return
			}
			copy(stored[16:], hash)
			_, err = f.Write(stored)
			if closeErr := f.Close(); err != nil || closeErr != nil {
				fail(500, "設定を保存できません")
				return
			}
		} else if !hmac.Equal(stored[16:], hash) {
			a.failures++
			if a.failures >= 5 {
				a.blocked = now.Add(time.Minute)
				a.failures = 0
			}
			fail(401, "PINが違います")
			return
		}
		a.failures = 0
		a.token = rand.Text()
		a.expires = now.Add(5 * time.Minute)
		reply.Encode(map[string]string{"Token": a.token})
		return
	}
	if a.token == "" || !hmac.Equal([]byte(q.Token), []byte(a.token)) || !now.Before(a.expires) {
		fail(401, "再ログインしてください")
		return
	}
	if q.Op == "logout" {
		a.token = ""
		reply.Encode(true)
		return
	}
	switch q.Op {
	case "register", "rename", "lost", "retire", "resume", "replace":
		if err := t.staff(r.Context(), q.Op, q.StaffChange); err != nil {
			fail(400, err.Error())
			return
		}
		reply.Encode(true)
		return
	case "add":
		if err := t.add(q.Name, q.Reason, q.Items, now); err != nil {
			fail(400, err.Error())
			return
		}
		reply.Encode(true)
		return
	case "month", "excel", "backup":
		t.mu.Lock()
		snapshot := t.data
		t.mu.Unlock()
		if q.Op == "backup" {
			w.Header().Set("Content-Disposition", "attachment; filename=trial.json")
			reply.Encode(snapshot)
			return
		}
		if _, err := time.Parse("2006-01", q.Month); err != nil {
			fail(400, "対象月を選択してください")
			return
		}
		m := monthly(snapshot, q.Month)
		if q.Op == "month" {
			reply.Encode(m)
			return
		}
		file, err := workbook(m)
		if err != nil {
			fail(500, "Excelの作成に失敗しました")
			return
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		w.Header().Set("Content-Disposition", "attachment; filename=Dakoku-"+q.Month+".xlsx")
		io.Copy(w, file)
		return
	}
	if q.Op == "correct" {
		if err := t.correct(q.Edit, now); err != nil {
			fail(400, err.Error())
			return
		}
		reply.Encode(true)
		return
	}
	if q.Op != "report" {
		fail(400, "invalid")
		return
	}
	if q.Day != "" {
		if _, err := time.Parse(time.DateOnly, q.Day); err != nil || q.Day > now.In(jst).Format(time.DateOnly) {
			fail(400, "日付を確認してください")
			return
		}
	}
	t.mu.Lock()
	data := t.data
	backup := t.backupState
	t.mu.Unlock()
	out := summary(data, q.Day, now)
	out.Backup = backup
	reply.Encode(out)
}
