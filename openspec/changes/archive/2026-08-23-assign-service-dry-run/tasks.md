## 1. Implement --dry-run flag

- [x] 1.1 Parse `--dry-run` from `sys.argv` in `main()` and strip it before
        determining token/file arguments
- [x] 1.2 Pass `dry_run` boolean into `process_service()`
- [x] 1.3 In `process_service()`: when `dry_run=True`, skip `wt_post` and treat
        each person as successfully assigned (stub returns `(201, {"id": "dry-run"})`)
- [x] 1.4 Print `=== DRY RUN (no writes) ===` header before processing when dry-run is active
- [x] 1.5 Pass `dry_run` into `update_service_metadata()` and print the fields that would be
        written instead of sending the Firestore `PATCH`
- [x] 1.6 Skip the Firebase token exchange entirely when dry-run is active
- [x] 1.7 Close with `Dry run: N would be assigned, M errors. Nothing written.` so the mode
        is unambiguous in the output

## 2. Verification

- [x] 2.1 Test dry-run with a valid JSON file — verify no POST calls are made and
        report shows OK for all assignments
- [x] 2.2 Test dry-run with an unknown person/team/role — verify errors are reported
        identically to a live run
- [x] 2.3 Test that normal run (without flag) is unchanged
- [x] 2.4 Update docstring in `assign_service.py` with `--dry-run` usage example
