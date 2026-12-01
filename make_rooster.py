#!/usr/bin/env python3
import openpyxl
from openpyxl.styles import Font, PatternFill, Alignment, Border, Side

rows = [
    ("2026-07-19", "Lid 17",       "Lid 06",  "Gitaar/zang", "Lid 03 (zang/cajon), Lid 56 (piano)"),
    ("2026-07-26", "Lid 37",     "Lid 56",   "Gitaar/zang", "Lid 53 (zang), Lid 44 (piano), Lid 14 (zang)"),
    ("2026-08-02", "Lid 15",  "Lid 56",   "Piano/zang",  "Lid 03 (zang/cajon), Lid 29 (viool)"),
    ("2026-08-09", "Lid 13",     "Lid 56",   "Gitaar/zang", "Lid 57 (zang/piano), Lid 14 (zang)"),
    ("2026-08-16", "Lid 17",        "⚠ ?",      "Gitaar/zang", "Lid 13 (zang), Lid 29 (viool), Lid 56 (piano, pm)"),
    ("2026-08-23", "Lid 54",     "Lid 06",  "Piano/zang",  "Lid 13 (gitaar/zang), Lid 27 (zang), Lid 29 (viool)"),
    ("2026-08-30", "Lid 13",     "Lid 06",  "Gitaar/zang", "Lid 12 (zang), Lid 14 (zang), Lid 57 (piano)"),
]

headers = ["Datum", "Worship Leader", "Geluid", "Instrument", "Team"]

wb = openpyxl.Workbook()
ws = wb.active
ws.title = "Zomerrooster 2026"

# Title row
ws.merge_cells("A1:E1")
title_cell = ws["A1"]
title_cell.value = "Zomerrooster Worship 2026"
title_cell.font = Font(bold=True, size=14)
title_cell.alignment = Alignment(horizontal="center")

# Header row
header_fill = PatternFill("solid", fgColor="1F4E79")
header_font = Font(bold=True, color="FFFFFF")
thin = Side(style="thin", color="CCCCCC")
border = Border(left=thin, right=thin, top=thin, bottom=thin)

for col, h in enumerate(headers, 1):
    cell = ws.cell(row=2, column=col, value=h)
    cell.fill = header_fill
    cell.font = header_font
    cell.alignment = Alignment(horizontal="center", vertical="center")
    cell.border = border

# Data rows
warn_fill = PatternFill("solid", fgColor="FFF2CC")
alt_fill  = PatternFill("solid", fgColor="F2F7FF")

for r_idx, row in enumerate(rows, 3):
    is_warning = "⚠" in row[2]
    fill = warn_fill if is_warning else (alt_fill if r_idx % 2 == 0 else PatternFill())
    for c_idx, val in enumerate(row, 1):
        cell = ws.cell(row=r_idx, column=c_idx, value=val)
        cell.alignment = Alignment(horizontal="left", vertical="center", wrap_text=True)
        cell.border = border
        if fill.fill_type:
            cell.fill = fill

# Column widths
ws.column_dimensions["A"].width = 13
ws.column_dimensions["B"].width = 22
ws.column_dimensions["C"].width = 12
ws.column_dimensions["D"].width = 15
ws.column_dimensions["E"].width = 52

ws.row_dimensions[1].height = 24
for r in range(2, 3 + len(rows)):
    ws.row_dimensions[r].height = 30

out = "zomerrooster-2026.xlsx"
wb.save(out)
print(f"Opgeslagen: {out}")
