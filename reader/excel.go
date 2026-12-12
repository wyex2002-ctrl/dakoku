package main

import (
	"bytes"
	"fmt"
	"github.com/xuri/excelize/v2"
)

func workbook(report MonthReport) (*bytes.Buffer, error) {
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", "月次集計"); err != nil {
		return nil, err
	}
	if _, err := f.NewSheet("勤務明細"); err != nil {
		return nil, err
	}
	style, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Color: []string{"11675B"}, Pattern: 1}})
	if err != nil {
		return nil, err
	}
	format := "[h]:mm:ss"
	hours, err := f.NewStyle(&excelize.Style{CustomNumFmt: &format})
	if err != nil {
		return nil, err
	}
	for _, sheet := range []string{"月次集計", "勤務明細"} {
		rows := [][]any{{"対象月", "氏名", "出勤日数（確定）", "実働時間", "休憩時間", "未退勤件数"}}
		start := 3
		if sheet == "月次集計" {
			for _, p := range report.People {
				rows = append(rows, []any{report.Month, p.Name, p.Days, p.Work, p.Break, p.Pending})
			}
		} else {
			start = 4
			rows = [][]any{{"出勤日", "氏名", "出勤時刻", "退勤日時", "実働時間", "休憩時間", "備考"}}
			for _, s := range report.Shifts {
				rows = append(rows, []any{s.Day, s.Name, s.Start, s.End, s.Work, s.Break, s.Note})
			}
		}
		if err = f.SetColWidth(sheet, "A", "G", 23); err != nil {
			return nil, err
		}
		if err = f.SetCellStyle(sheet, "A1", "G1", style); err != nil {
			return nil, err
		}
		for i, row := range rows {
			for j, value := range row {
				cell, _ := excelize.CoordinatesToCellName(j+1, i+1)
				if i > 0 && (j == start || j == start+1) && value != "" {
					var h, m, s int
					if _, err = fmt.Sscanf(value.(string), "%d:%d:%d", &h, &m, &s); err != nil {
						return nil, err
					}
					value = float64(h*3600+m*60+s) / 86400
					if err = f.SetCellStyle(sheet, cell, cell, hours); err != nil {
						return nil, err
					}
				}
				if err = f.SetCellValue(sheet, cell, value); err != nil {
					return nil, err
				}
			}
		}
	}
	return f.WriteToBuffer()
}
