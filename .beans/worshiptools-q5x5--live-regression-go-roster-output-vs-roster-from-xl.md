---
# worshiptools-q5x5
title: 'Live regression: Go roster output vs roster_from_xlsx.py'
status: todo
type: task
tags:
    - verification
created_at: 2026-09-03T08:47:45Z
updated_at: 2026-09-03T08:47:45Z
parent: worshiptools-x2z2
---

internal/roster is validated by a golden unit test and its output shape matches roster_from_xlsx.py (31 entries, identical keys, verified on the real workbook). Remaining: a full value-diff of the Go conversion vs the Python output on 'Sprekersrooster EGH.xlsx' with the same live member/service data. Needs a fresh token; easiest once qt8r exposes conversion in the TUI, or via a small throwaway runner. Reference Python output captured during 4qxj.
