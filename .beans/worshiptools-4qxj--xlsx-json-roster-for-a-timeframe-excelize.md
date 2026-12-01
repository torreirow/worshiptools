---
# worshiptools-4qxj
title: XLSX -> JSON roster for a timeframe (excelize)
status: completed
type: feature
priority: normal
created_at: 2026-09-03T05:47:05Z
updated_at: 2026-09-03T08:47:45Z
parent: worshiptools-x2z2
blocked_by:
    - worshiptools-31o1
---

Port the xlsx -> json roster logic to Go (`internal/roster`, using excelize), for a
user-chosen timeframe. This is the heaviest port (roster_from_xlsx.py ~23KB).

## Tasks

- [x] Read the xlsx with excelize; list sheets + detected date ranges (mirror the Python
      sheet/roster detection).
- [x] Let the user pick a sheet and a TIMEFRAME (date range) to process.
- [x] Apply the name-normalisation / mapping rules from roster_from_xlsx.py + mapping.json.
- [x] Produce a JSON roster (same shape the upload step consumes).
- [x] Golden-file tests: given a sample xlsx + mapping, assert the produced JSON.

## Acceptance

- A real `.xlsx` for a chosen timeframe produces a correct JSON roster, matching the Python
  output for the same input (regression-checked against roster_from_xlsx.py).

## Summary of Changes

Ported roster_from_xlsx.py to `internal/roster` (Go + excelize):
- `LoadMapping`/`ParseMapping`: mapping.json with column-order preserved, alias index (per-column
  + global scope), reference + ambiguity validation, and `ValidateAgainstMembers` (canonicalises
  keys to the API's exact spelling, incl. trailing-space names).
- Text helpers faithful to Python `norm`: NFC + apostrophe unification + whitespace collapse +
  case-fold (x/text), diacritics preserved.
- `Workbook` (excelize): sheet listing with date range + roster detection, default sheet
  "Rooster <year>", and robust date reading via raw serial -> ExcelDateToTime.
- `Convert`: date-range filter, team expansion, forbidden columns, persons columns (split +
  fallback), positional columns, service accounts (always/flag), notes ordering, service_name,
  and team+role merging. Output = the assign_service.py JSON shape (service_id null when unknown).

Validation: a golden unit test drives every rule (team expansion, positional split,
placeholder/fallback, forbidden, service accounts, notes order, merge, whitespace rename, date
filter). The output shape was confirmed against a live roster_from_xlsx.py run on the real
workbook (31 entries, identical keys). A full value-diff vs Python is tracked as worshiptools-q5x5.

12 roster tests (47 total) pass; gofmt/vet clean; builds via the flake.
