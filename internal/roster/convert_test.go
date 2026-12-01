package roster

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// buildWorkbook writes a temporary xlsx with the given header + data rows.
// A data row's first cell may be a time.Time (date) or a string.
func buildWorkbook(t *testing.T, sheet string, header []string, rows [][]any) *Workbook {
	t.Helper()
	f := excelize.NewFile()
	idx, err := f.NewSheet(sheet)
	if err != nil {
		t.Fatalf("NewSheet: %v", err)
	}
	f.SetActiveSheet(idx)
	_ = f.DeleteSheet("Sheet1")

	for i, h := range header {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			t.Fatalf("SetCellValue header: %v", err)
		}
	}
	for r, row := range rows {
		for c, val := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			if err := f.SetCellValue(sheet, cell, val); err != nil {
				t.Fatalf("SetCellValue: %v", err)
			}
		}
	}
	path := filepath.Join(t.TempDir(), "roster.xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("SaveAs: %v", err)
	}
	_ = f.Close()

	wb, err := OpenWorkbook(path)
	if err != nil {
		t.Fatalf("OpenWorkbook: %v", err)
	}
	t.Cleanup(func() { _ = wb.Close() })
	return wb
}

var convHeader = []string{
	"Datum", "Team", "Muziek ondersteuning", "Spreker", "Geluid", "Scherm",
	"Video Regie", "Ministry team", "Dienst", "Projectcollecte voor:", "Bijz",
}

func TestConvertGolden(t *testing.T) {
	m := loadTestMapping(t)
	wb := buildWorkbook(t, "Rooster 2026", convHeader, [][]any{
		// in range
		{time.Date(2026, 9, 13, 0, 0, 0, 0, time.UTC), "Team 2", "iets", "Lid 04",
			"Lid 07", "Lid 07/Lid 56", "Lid 47 / ntb", "JA?", "Ochtenddienst", "Goed doel", "let op"},
		// before `from` -> excluded
		{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), "Team 2", "", "", "", "", "", "", "", "", ""},
		// no date -> skipped
		{"geen datum", "Team 2", "", "", "", "", "", "", "", "", ""},
	})

	res, err := wb.Convert(m, Options{
		Sheet:   "Rooster 2026",
		Today:   time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		Offline: true,
	})
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if len(res.Entries) != 1 {
		t.Fatalf("want 1 entry (date filter), got %d", len(res.Entries))
	}

	want := Entry{
		Date:        "2026-09-13",
		ServiceID:   nil,
		ServiceName: "Team 2 - Lid 04",
		Notes:       "Team 2\nOchtenddienst\nProjectcollecte: Goed doel\nlet op",
		Assignments: []Assignment{
			{Team: "Worship Team", Role: "Worship Leader", Persons: []string{"Lid 17"}},
			{Team: "Worship Team", Role: "Gitaar", Persons: []string{"Lid 17"}},
			{Team: "Worship Team", Role: "Piano", Persons: []string{"Lid 23"}},
			{Team: "Leiding & Woord", Role: "Spreker", Persons: []string{"Externe Spreker"}},
			{Team: "Tech Team", Role: "Audio", Persons: []string{"Lid 07"}},
			{Team: "Tech Team", Role: "Media", Persons: []string{"Lid 07", "Lid 56", "Media PC EGH"}},
			{Team: "Tech Team", Role: "Regie video", Persons: []string{"Lid 47"}},
			{Team: "Tech Team", Role: "Camera Operator", Persons: []string{}},
			{Team: "Worship Team", Role: "Team", Persons: []string{"Teams Worship"}},
			{Team: "Ministry", Role: "Ministry", Persons: []string{"Ministry Team"}},
		},
	}
	if !reflect.DeepEqual(res.Entries[0], want) {
		t.Errorf("entry mismatch:\n got %+v\nwant %+v", res.Entries[0], want)
	}
	if len(res.Unknown) != 0 {
		t.Errorf("expected no unknowns (speaker uses fallback), got %+v", res.Unknown)
	}
	// forbidden column produced a warning
	foundForbidden := false
	for _, w := range res.Warnings {
		if w.Column == "Muziek ondersteuning" && strings.Contains(w.Message, "procedurally unused") {
			foundForbidden = true
		}
	}
	if !foundForbidden {
		t.Errorf("expected forbidden-column warning, got %+v", res.Warnings)
	}

	// The JSON marshals with a null service_id and merged Media persons.
	js, err := MarshalEntries(res.Entries)
	if err != nil {
		t.Fatalf("MarshalEntries: %v", err)
	}
	s := string(js)
	if !strings.Contains(s, `"service_id": null`) || !strings.Contains(s, `"Camera Operator"`) {
		t.Errorf("JSON missing expected fields:\n%s", s)
	}
}

func TestConvertServiceIDResolution(t *testing.T) {
	m := loadTestMapping(t)
	wb := buildWorkbook(t, "Rooster 2026", convHeader, [][]any{
		{time.Date(2026, 9, 13, 0, 0, 0, 0, time.UTC), "Team 2", "", "ntb",
			"", "", "", "-", "", "", ""},
	})
	res, err := wb.Convert(m, Options{
		Sheet:      "Rooster 2026",
		Today:      time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		ServiceMap: map[string][]ServiceRef{"2026-09-13": {{ID: "svc-1", Name: "Dienst"}}},
	})
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	if len(res.Entries) != 1 || res.Entries[0].ServiceID == nil || *res.Entries[0].ServiceID != "svc-1" {
		t.Fatalf("service_id not resolved: %+v", res.Entries[0])
	}
	// Ministry team "-" is falsy => no Ministry assignment; Spreker "ntb" placeholder => empty persons.
	for _, a := range res.Entries[0].Assignments {
		if a.Team == "Ministry" {
			t.Errorf("Ministry should be absent for '-'")
		}
		if a.Role == "Spreker" && len(a.Persons) != 0 {
			t.Errorf("Spreker 'ntb' should yield empty persons, got %v", a.Persons)
		}
	}
}

func TestSheetListAndDefault(t *testing.T) {
	wb := buildWorkbook(t, "Rooster 2026", convHeader, [][]any{
		{time.Date(2026, 9, 13, 0, 0, 0, 0, time.UTC), "Team 2", "", "", "", "", "", "", "", "", ""},
	})
	infos, err := wb.SheetList(time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("SheetList: %v", err)
	}
	if len(infos) != 1 {
		t.Fatalf("want 1 sheet, got %d", len(infos))
	}
	got := infos[0]
	if !got.Default || !got.IsRoster || got.MinDate != "2026-09-13" || got.MaxDate != "2026-09-13" {
		t.Errorf("sheet info = %+v", got)
	}
}
