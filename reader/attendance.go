package main

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type ExtraPunch struct {
	Action     *int
	Date, Time string
}
type Addition struct{ Items []ExtraPunch }

func validNext(last, next int) bool {
	switch last {
	case 1:
		return next == 0
	case 2:
		return next == 3
	default:
		return next == 1 || next == 2
	}
}
func (t *Terminal) add(name, reason string, items []ExtraPunch, now time.Time) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	d := t.data
	k := d.find(name)
	reason = strings.TrimSpace(reason)
	if k == "" || reason == "" || len([]rune(reason)) > 100 || len(items) < 1 || len(items) > 2 {
		return errors.New("社員、日時と追加理由を確認してください")
	}
	d.Records = append([]Punch(nil), d.Records...)
	d.Corrections = append([]Correction(nil), d.Corrections...)
	for _, item := range items {
		if len(item.Time) == 5 {
			item.Time += ":00"
		}
		at, err := time.ParseInLocation(time.DateTime, item.Date+" "+item.Time, jst)
		if err != nil || at.Year() < 1 || len(item.Time) != 8 || at.After(now) || item.Action == nil || *item.Action < 0 || *item.Action > 3 {
			return errors.New("現在までの正しい日時と種別を指定してください")
		}
		pos := len(d.Records)
		for i, p := range d.Records {
			if p.Key != k {
				continue
			}
			if p.At.Truncate(time.Second).Equal(at) {
				return errors.New("同じ時刻に打刻があります")
			}
			if p.At.After(at) {
				pos = i
				break
			}
		}
		d.Records = append(d.Records, Punch{})
		copy(d.Records[pos+1:], d.Records[pos:])
		d.Records[pos] = Punch{k, *item.Action, at}
		for i, c := range d.Corrections {
			if c.Index >= pos {
				d.Corrections[i].Index++
			}
		}
		d.Corrections = append(d.Corrections, Correction{Index: pos, After: at, Changed: now.In(jst), Reason: reason, Manual: true})
	}
	last := 1
	for _, p := range d.Records {
		if p.Key != k {
			continue
		}
		if !validNext(last, p.Action) {
			return errors.New("打刻順を確認してください。勤務や休憩を途中に追加する場合は開始と終了を一緒に入力してください")
		}
		last = p.Action
	}
	return t.commit(d)
}

type Shift struct {
	Name, Day, Start, End, Work, Break, Note string
}
type Totals struct {
	Name, Work, Break string
	Days, Pending     int
}
type MonthReport struct {
	Month  string
	People []Totals
	Shifts []Shift
}
type shiftState struct {
	start, rest time.Time
	pause       time.Duration
}

func duration(d time.Duration) string {
	seconds := int(d / time.Second)
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}
func shifts(d Data, visit func(string, shiftState, time.Time)) {
	open := map[string]shiftState{}
	for _, p := range d.Records {
		s := open[p.Key]
		at := p.At.In(jst).Truncate(time.Second)
		switch p.Action {
		case 0:
			s = shiftState{start: at}
		case 2:
			s.rest = at
		case 3:
			if !s.rest.IsZero() {
				s.pause += at.Sub(s.rest)
				s.rest = time.Time{}
			}
		case 1:
			if !s.start.IsZero() {
				visit(p.Key, s, at)
			}
			delete(open, p.Key)
			continue
		}
		open[p.Key] = s
	}
	for k, s := range open {
		if !s.start.IsZero() {
			visit(k, s, time.Time{})
		}
	}
}
func notices(d Data, now time.Time) map[string]string {
	out := map[string]string{}
	shifts(d, func(k string, s shiftState, end time.Time) {
		if !end.IsZero() {
			return
		}
		old := s.start.Format(time.DateOnly) < now.In(jst).Format(time.DateOnly)
		msg := ""
		if !s.rest.IsZero() && (old || now.Sub(s.rest) >= 2*time.Hour) {
			msg = "休憩終了を確認"
		}
		if old || now.Sub(s.start) >= 12*time.Hour {
			if msg != "" {
				msg += "・"
			}
			msg += "退勤を確認"
		}
		if msg != "" {
			out[k] = s.start.Format("01/02 15:04") + " 出勤　" + msg
		}
	})
	return out
}
func monthly(d Data, month string) MonthReport {
	type sum struct {
		days        map[string]bool
		work, pause time.Duration
		pending     int
	}
	totals := map[string]*sum{}
	for k := range d.Names {
		totals[k] = &sum{days: map[string]bool{}}
	}
	r := MonthReport{month, []Totals{}, []Shift{}}
	shifts(d, func(k string, s shiftState, end time.Time) {
		if s.start.Format("2006-01") != month || totals[k] == nil {
			return
		}
		x := totals[k]
		day := s.start.Format(time.DateOnly)
		row := Shift{Name: d.Names[k], Day: day, Start: s.start.Format(time.TimeOnly)}
		if end.IsZero() {
			x.pending++
			row.Note = "未退勤"
			if !s.rest.IsZero() {
				row.Note = "休憩中・未退勤"
			}
		} else {
			x.days[day] = true
			work := end.Sub(s.start) - s.pause
			x.work += work
			x.pause += s.pause
			row.End = end.Format(time.DateTime)
			row.Work = duration(work)
			row.Break = duration(s.pause)
		}
		r.Shifts = append(r.Shifts, row)
	})
	for k, x := range totals {
		if d.Status[k] == "退職" && len(x.days) == 0 && x.pending == 0 {
			continue
		}
		r.People = append(r.People, Totals{d.Names[k], duration(x.work), duration(x.pause), len(x.days), x.pending})
	}
	sort.Slice(r.People, func(i, j int) bool { return r.People[i].Name < r.People[j].Name })
	sort.Slice(r.Shifts, func(i, j int) bool {
		a, b := r.Shifts[i], r.Shifts[j]
		return a.Day+a.Start+a.Name < b.Day+b.Start+b.Name
	})
	return r
}
