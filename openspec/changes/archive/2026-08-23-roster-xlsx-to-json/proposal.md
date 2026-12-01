## Why

The EGH roster is maintained in `Sprekersrooster EGH.xlsx`, but the only importer we
have (`create_roster_json.py`) reads CSV. Every planning round therefore starts with
manual work: export a sheet to CSV, split cells that hold two people, expand `Team 1/2/3`
into the actual musicians, and rewrite every first name ("Lid 56", "Lid 22", "Lid 35lo") into
the exact WorshipTools member name. That translation is done by hand, it is invisible when
it goes wrong, and a wrong-but-existing name silently schedules the wrong volunteer.

Reading the xlsx directly and moving the name translation into a reviewed mapping file
removes the manual step and makes every unresolved name visible instead of silent.

## What Changes

- **New script `roster_from_xlsx.py`** that reads a sheet from the roster xlsx and writes
  the same assignments-JSON that `assign_service.py` already consumes. The output contract
  is unchanged, so the two scripts stay decoupled.
- **New mapping file `mapping.json`** holding all EGH-specific knowledge as data: alias to
  canonical member name, the three worship team line-ups with their per-team roles, the
  column-to-team/role table, placeholder vocabulary, and the always-scheduled service
  accounts. No volunteer names or role mappings in code.
- **Sheet selection**: `--list-sheets` prints every sheet with its row count, date range and
  which one is the default; `--sheet` overrides it. Default is `Rooster <current year>`.
  `--from` / `--to` bound the date range (default: today onward), because the roster sheets
  contain history back to 2022.
- **Unresolved names surface, never guess**: a known placeholder (`ntb`, `?`, `-`) yields an
  empty `persons` list, an unknown name yields `"NOT_FOUND: <raw value>"` plus a warning
  summary at the end of the run. No fuzzy matching.
- **A column may declare a fallback person.** The `Spreker` column falls back to the
  `Externe Spreker` account, so an external speaker is visibly scheduled as such instead of
  silently disappearing from the service. The real name stays in the service name.
- **Read-only against the API**: only `GET /service` (service ID per date) and
  `GET /people` (validate member names). No POST, no DELETE, no Firestore write — all
  writing stays in `assign_service.py`.
- **BREAKING**: `create_roster_json.py` is renamed to `roster_from_csv.py` so both importers
  are named after their input format. The flake menu, README and its spec follow.
- **New dependency**: `openpyxl` added to the Nix dev shell.

## Capabilities

### New Capabilities
- `roster-xlsx-to-json`: reading a roster sheet from the EGH xlsx and writing the
  assignments-JSON consumed by `assign_service.py`, including sheet selection, date
  filtering, cell parsing, notes/service-name composition and unresolved-value reporting.
- `roster-mapping`: the `mapping.json` contract — sections, resolution order, validation
  performed at load time, and the guarantee that a canonical WorshipTools member name is
  defined in exactly one place.

### Modified Capabilities
- `roster-csv-to-json`: the script is renamed from `create_roster_json.py` to
  `roster_from_csv.py`. Behaviour is unchanged; only the entry point name changes.

## Impact

**New files**
- `roster_from_xlsx.py` — the importer
- `mapping.json` — EGH mapping data; version-controlled (decided: it holds volunteer names
  but no credentials, and team line-up changes are worth having in `git log`)

**Renamed**
- `create_roster_json.py` → `roster_from_csv.py`

**Modified**
- `flake.nix` — add `openpyxl` to the Python package set; update the menu (line 50) with the
  new script names
- `README.md` — script table (line 367) and usage section (line 343)
- `openspec/specs/roster-csv-to-json/spec.md` — script name in the requirement text

**Unchanged**
- `assign_service.py` — the JSON contract is identical. An empty `persons` list already
  results in no API call; a `service_id` of `null` already logs an error and skips the entry.

**API surface**: REST only, read-only — `GET /v1/account/{accountId}/service` and
`GET /v1/account/{accountId}/people`. The auth flow is untouched (`token.txt` via
`get_token.py`); Firestore is not touched.

**Verified member names used by the mapping** (from `list_members.py --roles`):
`Media PC EGH` → Tech Team / Media, `Teams Worship` → Worship Team / Team,
`Ministry Team` → Ministry / Ministry.
