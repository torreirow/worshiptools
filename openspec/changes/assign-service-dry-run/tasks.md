## 1. Implement --dry-run flag

- [ ] 1.1 Parse `--dry-run` from `sys.argv` in `main()` and strip it before
        determining token/file arguments
- [ ] 1.2 Pass `dry_run` boolean into `process_service()`
- [ ] 1.3 In `process_service()`: when `dry_run=True`, skip `wt_post` and treat
        each person as successfully assigned (stub returns `(201, {"id": "dry-run"})`)
- [ ] 1.4 Print `=== DRY RUN (no writes) ===` header before processing when dry-run is active

## 2. Verification

- [ ] 2.1 Test dry-run with a valid JSON file — verify no POST calls are made and
        report shows OK for all assignments
- [ ] 2.2 Test dry-run with an unknown person/team/role — verify errors are reported
        identically to a live run
- [ ] 2.3 Test that normal run (without flag) is unchanged
- [ ] 2.4 Update docstring in `assign_service.py` with `--dry-run` usage example
