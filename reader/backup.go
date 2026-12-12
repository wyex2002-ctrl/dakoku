package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

var daily = regexp.MustCompile(`^\d{4}-\d\d-\d\d\.json$`)

// Called with the terminal mutex held. Failure to back up a saved punch
// is reported separately so staff do not retry a successful punch.
func (t *Terminal) backup() {
	dir := filepath.Join(filepath.Dir(t.path), "backups")
	t.backupState = "バックアップ失敗。保存先をご確認ください"
	if os.MkdirAll(dir, 0700) != nil {
		return
	}
	now := time.Now().In(jst)
	if save(filepath.Join(dir, now.Format(time.DateOnly)+".json"), t.data) != nil {
		return
	}
	t.backupState = "自動バックアップ済み " + now.Format(time.DateTime)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var files []string
	for _, f := range entries {
		if f.Type().IsRegular() && daily.MatchString(f.Name()) {
			files = append(files, f.Name())
		}
	}
	sort.Strings(files)
	for len(files) > 30 {
		if os.Remove(filepath.Join(dir, files[0])) != nil {
			return
		}
		files = files[1:]
	}
}
func (t *Terminal) commit(d Data) error {
	if save(t.path, d) != nil {
		return errors.New("保存できません。変更はありません")
	}
	t.data = d
	t.backup()
	return nil
}
func (t *Terminal) startBackup() error {
	if _, err := os.Stat(t.path); err == nil {
		path := t.path + ".pre-v0.3.0"
		if _, err = os.Stat(path); os.IsNotExist(err) {
			if err = save(path, t.data); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		t.backup()
	}
	return nil
}
