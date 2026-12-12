package main

import (
	"errors"
	"strings"
	"time"
)

// Records are append-only in position, so the original index identifies a punch.
type Correction struct {
	Index                  int
	Before, After, Changed time.Time
	Reason                 string
}
type Edit struct {
	Index              *int
	Revision           int
	Date, Time, Reason string
}

func (t *Terminal) correct(q Edit, now time.Time) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	d := t.data
	if q.Index == nil || *q.Index < 0 || *q.Index >= len(d.Records) || q.Revision != len(d.Corrections) {
		return errors.New("記録が更新されました。閉じて再度選択してください")
	}
	reason := strings.TrimSpace(q.Reason)
	if reason == "" || len([]rune(reason)) > 100 {
		return errors.New("修正理由を100文字以内で入力してください")
	}
	if len(q.Time) == 5 {
		q.Time += ":00"
	}
	at, err := time.ParseInLocation(time.DateTime, q.Date+" "+q.Time, jst)
	if err != nil || len(q.Time) != 8 || at.Year() < 1 || at.After(now) {
		return errors.New("現在までの正しい日時を指定してください")
	}
	i := *q.Index
	p := d.Records[i]
	if p.At.Truncate(time.Second).Equal(at) {
		return errors.New("修正前と異なる日時を指定してください")
	}
	for n, other := range d.Records {
		if other.Key != p.Key || n == i {
			continue
		}
		if n < i && !other.At.Truncate(time.Second).Before(at) || n > i && !other.At.Truncate(time.Second).After(at) {
			return errors.New("前後の打刻と重ならないよう、打刻順に日時を指定してください")
		}
	}
	// Copy before editing so readers and failed saves keep the previous snapshot.
	d.Records = append([]Punch(nil), d.Records...)
	d.Records[i].At = at
	d.Corrections = append(d.Corrections, Correction{i, p.At, at, now.In(jst), reason})
	if save(t.path, d) != nil {
		return errors.New("保存できません。変更はありません")
	}
	t.data = d
	return nil
}
