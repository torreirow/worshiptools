package roster

import (
	"fmt"
	"strconv"
	"time"

	"github.com/xuri/excelize/v2"
)

// rosterMarkers are columns every roster sheet has; used to tell a roster sheet
// from a scratch sheet.
var rosterMarkers = []string{"Spreker", "LVD", "Geluid", "Scherm", "Video Regie"}

// Workbook wraps an opened xlsx file.
type Workbook struct {
	f    *excelize.File
	Path string
}

// OpenWorkbook opens an xlsx roster workbook.
func OpenWorkbook(path string) (*Workbook, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, err
	}
	return &Workbook{f: f, Path: path}, nil
}

// Close releases the workbook.
func (w *Workbook) Close() error { return w.f.Close() }

// Sheets returns the sheet names.
func (w *Workbook) Sheets() []string { return w.f.GetSheetList() }

func (w *Workbook) hasSheet(name string) bool {
	for _, s := range w.f.GetSheetList() {
		if s == name {
			return true
		}
	}
	return false
}

// headerMap maps header text to a 0-based column index, from the first row.
func (w *Workbook) headerMap(sheet string) (map[string]int, error) {
	rows, err := w.f.GetRows(sheet)
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	if len(rows) == 0 {
		return out, nil
	}
	for idx, v := range rows[0] {
		if v != "" {
			out[v] = idx
		}
	}
	return out, nil
}

// rowDate reads the date in column A of an Excel row (1-based). Non-date cells
// (text or empty) yield ok=false, matching the Python isinstance(datetime) check.
func (w *Workbook) rowDate(sheet string, excelRow int) (time.Time, bool) {
	raw, err := w.f.GetCellValue(sheet, fmt.Sprintf("A%d", excelRow), excelize.Options{RawCellValue: true})
	if err != nil || raw == "" {
		return time.Time{}, false
	}
	serial, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return time.Time{}, false
	}
	t, err := excelize.ExcelDateToTime(serial, false)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func isRosterSheet(headers map[string]int) bool {
	n := 0
	for _, m := range rosterMarkers {
		if _, ok := headers[m]; ok {
			n++
		}
	}
	return n >= 3
}

func defaultSheetName(today time.Time) string {
	return fmt.Sprintf("Rooster %d", today.Year())
}

// SheetInfo describes one sheet for the sheet picker.
type SheetInfo struct {
	Name     string
	Rows     int
	MinDate  string // YYYY-MM-DD or ""
	MaxDate  string
	IsRoster bool
	Default  bool
}

// SheetList returns per-sheet metadata: row count, date range, roster flag and
// which sheet is the default for today.
func (w *Workbook) SheetList(today time.Time) ([]SheetInfo, error) {
	def := defaultSheetName(today)
	var out []SheetInfo
	for _, name := range w.f.GetSheetList() {
		rows, err := w.f.GetRows(name)
		if err != nil {
			return nil, err
		}
		headers, err := w.headerMap(name)
		if err != nil {
			return nil, err
		}
		var minD, maxD string
		for r := 2; r <= len(rows); r++ {
			if d, ok := w.rowDate(name, r); ok {
				iso := d.Format("2006-01-02")
				if minD == "" || iso < minD {
					minD = iso
				}
				if maxD == "" || iso > maxD {
					maxD = iso
				}
			}
		}
		out = append(out, SheetInfo{
			Name:     name,
			Rows:     len(rows),
			MinDate:  minD,
			MaxDate:  maxD,
			IsRoster: isRosterSheet(headers),
			Default:  name == def,
		})
	}
	return out, nil
}
