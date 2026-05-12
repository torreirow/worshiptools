## Context

`assign_service.py` currently always performs live POST calls when run. There is no way
to validate a JSON input file without making actual assignments. The `--dry-run` flag
adds a preview mode that runs all validation but skips the POST step.

## Goals / Non-Goals

**Goals:**
- `--dry-run` flag prevents any POST calls from being made
- All name resolution and validation still runs (members, teams, roles)
- Report output is identical to a live run, with a DRY RUN header
- Existing behaviour without the flag is completely unchanged

**Non-Goals:**
- No changes to the JSON input format
- No simulation of API errors (network failures, 401, etc.)
- No changes to other scripts

## Decisions

### Flag placement: `--dry-run` as CLI argument

`assign_service.py` currently accepts `[wt_token] <file>`. The flag is added as an
optional argument parseable with a simple loop over `sys.argv`, consistent with the
existing minimal CLI style (no argparse dependency).

Accepted forms:
```
python assign_service.py --dry-run assignments.json
python assign_service.py <wt_token> --dry-run assignments.json
```

### Dry-run skips only the POST in `wt_post`

A `dry_run` boolean is passed through to `process_service`. When `True`, the `wt_post`
call is replaced by a local stub that returns `(201, {"id": "dry-run"})`. All other
logic (name lookup, team/role resolution, error detection) runs unchanged.

This keeps the dry-run path identical to the live path — same code, same output, one
conditional skip.

## Risks / Trade-offs

**[False confidence]** Dry-run validates names but cannot detect if a person is
already assigned (no GET endpoint exists). A dry-run showing all OK does not guarantee
the live run produces identical results. → Mitigation: add "(no write)" annotation
to the DRY RUN header to set expectations.
