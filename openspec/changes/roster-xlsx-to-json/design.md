## Context

See proposal.md - Why.

**The source file.** `Sprekersrooster EGH.xlsx` has seven sheets. Three of them
(`Rooster 2025`, `Rooster 2026`, `Rooster 2027`) are copies of each other holding the same
history back to 2022-01-02, each with its own year filled in; 226 dates appear in more than
one sheet. The remaining four (`Blad4`, `Blad5`, `Sprekers`, `Adressen EGH`) are not rosters.
`Rooster 2026` also contains rows for Jan-Mar 2027 that are empty while `Rooster 2027` has
them filled, so "richest row wins" is not a safe rule — the sheet must be chosen explicitly.

**Roster columns** (A-Q, header in row 1):

| Col | Header | Use |
|-----|--------|-----|
| A | `Komende zondag: <date>` | service date (a real `datetime`) |
| B | `Dienst` | note |
| C | `Onderwerp ` | note (note the trailing space in the header) |
| D | `Spreker` | assignment + service name |
| E | `LVD` | Leiding & Woord / Leiding van dienst |
| F | `Ministry team` | flag |
| G | `Directe Bijzonderheden` | note (bottom) |
| H | `Indirecte bijzonderheden` | note (bottom) |
| I | `Aankondigen mededelingen` | unused |
| J | `Projectcollecte voor:` | note |
| K | `Muziek Leiding / Aanspreekpunt` | **entry point** — `Team 1`/`Team 2`/`Team 3` |
| L | `Muziek ondersteuning` | forbidden by procedure |
| M | `Geluid` | Tech Team / Audio |
| N | `Scherm` | Tech Team / Media |
| O | `Video Regie` | Tech Team / Regie video + Camera Operator |
| P | `Kinderclub` | unused |
| Q | `Opmerkingen algemeen` | unused |

**Why names cannot be matched automatically.** Cells hold first names only (`Wouter`,
`Edith`), abbreviated surnames (`Jan vd Vegt`), inconsistent diacritics (`Jaír` U+00ED on
2026-05-03 vs `Jaïr` U+00EF on 2026-05-24 — the same person, invisible in Excel), casing
typos (`BErtwin`), and nicknames (`Jeffrey` = `Jeff Van Ark`). An attempt to resolve these
against the `Adressen EGH` sheet produced five ambiguous first names (`Henk`, `Matthijs`,
`Wieteke`, `Joshua`, `Robert`), surname forms that do not match WorshipTools
(`Lucas Poel-v.der Vegt` vs `Lucas Poel`), and one row where a phone number sat in the
surname column. Worse, the same first name means different people per column: `Henk` in
`LVD` is Henk van Dijk, `Henk` in column K is Henk Kelder. Both exist in WorshipTools, so a
wrong match is accepted by the API and looks identical to a correct one.

**API constraints.** `assign_service.py` matches members on the exact, case-sensitive string
`firstName + " " + lastName`, and resolves a role UUID through team name → role name. The
assignment endpoint requires a role, so even the service accounts need a team/role address.

## Goals / Non-Goals

**Goals:**
- Every EGH-specific fact (names, team line-ups, column semantics) lives in `mapping.json`,
  not in code.
- A name that cannot be resolved is visible in the output and in the run summary. Silence is
  reserved for values that are known to mean "nobody yet".
- The output JSON is byte-compatible with what `assign_service.py` already accepts, so no
  change to that script is needed.
- A canonical WorshipTools member name is written in exactly one place in `mapping.json`.

**Non-Goals:**
- No fuzzy or phonetic name matching, and no heuristics over the `Adressen EGH` sheet. If a
  name is not in the mapping, it is reported, not guessed.
- No writing: no assignment POST, no Firestore PATCH, no roster write-back into the xlsx.
- No support for the summer layout (an individual in column K plus a band list in column L).
  The summer roster is produced by a separate flow.
- No ODS support. If the roster is ever delivered as `.ods`, convert it first
  (`libreoffice --headless --convert-to xlsx`).

## Decisions

### 1. One `mapping.json`, not several files

Sections `columns`, `people`, `teams`, `service_accounts`, `placeholders` in a single
document.

*Rationale*: `teams` and `service_accounts` reference names defined in `people`. In one
document those references are validated in a single pass; across files they become a class
of dangling-reference bugs plus a loader that must define merge order and conflict rules,
which JSON gives us nothing for. The realistic size is ~45 people, 3 teams and one column
table — roughly 300 lines, comfortably one file.

*Alternatives*: separate `people.json` / `teams.json` / `lvd.json` / `columns.json` — better
if different people maintained each section, which is not the case today. Revisit by
splitting `teams` out first, since its line-ups change per season while `people` does not.
TOML via stdlib `tomllib` would allow comments ("Henk = van Dijk in LVD, Kelder in music"),
which is genuinely useful in a hand-maintained mapping, but the nested list-of-tables shape
makes `teams` noticeably more verbose. JSON was chosen for consistency with the rest of the
repo; annotations use `_comment` keys.

### 2. The canonical member name is the key of `people`

```json
"people": {
  "Henk van Dijk":   { "aliases": ["Henk"], "columns": ["LVD", "Spreker"] },
  "Henk Kelder":     { "aliases": ["Henk"], "columns": ["Muziek Leiding / Aanspreekpunt"] },
  "Jair Poel":       { "aliases": ["Jaïr", "Jaír", "Jair"] },
  "Jeff Van Ark":    { "aliases": ["Jeffrey"] },
  "László Schouten": { "aliases": ["Laszlo"] },
  "Robert in ’t Veld": { "aliases": ["Robert"] }
}
```

*Rationale*: the string that must be exact and unique is the WorshipTools name, so making it
the key gives uniqueness for free and guarantees it is written once. `teams` and
`service_accounts` only reference it, and the loader rejects a reference that is not a key —
which catches exactly the bug already present in `egh-rooster-2026-07.json`, where both
`Robert in 't Veld` (ASCII apostrophe) and `Robert in ’t Veld` (U+2019) appear and one of
them is rejected by the API.

*Alternative*: slug keys (`henk_kelder`) with the canonical name in a `wt` field. Rejected —
it adds an indirection layer without removing anything.

### 3. `columns` scoping resolves ambiguous first names

A person without a `columns` field is a candidate in every column; with `columns`, only in
those. The same alias appearing twice within one column is a load-time error, not
last-one-wins.

*Rationale*: this is the mechanism that keeps `Henk` in `LVD` and `Henk` in column K apart,
as data rather than as special-case code. It also replaces the separate LVD mapping file
that was considered earlier.

### 4. Column K is the entry point; teams are always `Team 1`/`Team 2`/`Team 3`

Column K decides which worship team is on duty; `teams` expands it into one assignment per
(person, role) pair. Verified against `Rooster 2026` for May 2026: column K holds
`Team 1`/`Team 2`/`Team 3` and column L is empty in every row.

If column K holds anything else (the summer layout, or a typo), no Worship Team assignments
are produced and a warning is emitted.

*Rationale*: half-filling the worship roster from an unrecognised value is worse than
leaving it empty — an empty slot is visible in WorshipTools, a wrong one is not.

### 5. Column L is `forbidden`, and being non-empty is a warning

*Rationale*: the procedure says column L is not used. Silently ignoring it means a procedure
violation goes unnoticed and people quietly go missing from the planning. Encoding it as
`"kind": "forbidden"` in `columns` puts the procedure in the mapping file rather than in
someone's head.

### 6. `Video Regie` is positional: index 0 = Regie video, index 1 = Camera Operator

Confirmed by the user and consistent with two already-applied files: 2026-07-12
`Robert / Joshua` → Regie video = Robert in ’t Veld, Camera Operator = Joshua EGH; and
2026-08-02 `Jaïr / Jeffrey` → Regie video = Jair Poel, Camera Operator = Jeff Van Ark.

The order lives in `columns` as a list, not in code, so a future change to the convention is
a data edit.

*Note on other columns*: a scan of 2025-onward shows separators are not unique to column O —
`Muziek ondersteuning` 13/40 cells, `Scherm` 6/63 (`Boaz/Wouter`), `LVD` 5/213
(`Aron & Chris`), `Geluid` 3/86 (`Jair/Lars`). Splitting therefore happens everywhere; only
column O treats position as meaningful. Elsewhere the split values are equal members of one
`persons` list.

### 7. Two tiers of "no name": placeholder vs unresolved

| Cell value | Output | Warning |
|---|---|---|
| `ntb`, `n.t.b.`, `?`, `-`, `x`, `onbekend` (in `placeholders`) | `"persons": []` | no |
| any other unmapped value | `"persons": ["NOT_FOUND: <raw>"]` | yes |

*Rationale*: `ntb` means "not decided yet" — a known, expected state that should not cost
attention. An unrecognised name means the mapping is incomplete, which must. Keeping the raw
value inside the `NOT_FOUND` string means the JSON itself says what failed. It is also safe
to hand the file straight to `assign_service.py`: an empty `persons` list produces no API
call, and a `NOT_FOUND: …` string is rejected by its member lookup with an error, so nobody
is scheduled by accident.

### 8. `Spreker` falls back to the `Externe Spreker` account

External speakers (`Arjen Verboom`, `Willem Ouweneel`, `Geert Mollema`) are legitimately not
WorshipTools members, so `NOT_FOUND` would be wrong — there is nothing to fix in the mapping.
Column D carries `"fallback": "Externe Spreker"`: an unresolved value is assigned to that
placeholder account, without a warning, and the real name still lands in the service name.

*Rationale*: dropping the value silently (the earlier design) left the Spreker role empty in
WorshipTools, which reads as "no speaker arranged" rather than "external speaker". The account
exists in the member list with the role `Leiding & Woord / Spreker`, so it is the org's own
answer to this case.

*Alternative*: keep dropping it and rely on the service name. Rejected — the service name is
free text nobody filters on, while the Spreker role is what the planning view shows.

The mechanism is generic: any `persons` column may declare `fallback`, and the loader rejects
a fallback that is not defined in `people`.

### 8b. Member names are matched on their stripped form

WorshipTools stores `Melenie van Dijk-Jobben` with a trailing space in `lastName`, so the API
returns `'Melenie van Dijk-Jobben '`. `assign_service.py` matches on the raw
`firstName + " " + lastName`, so the output must carry that exact string — but writing an
invisible trailing space into `mapping.json` is a trap.

Validation therefore compares stripped forms, and a key that matches only after stripping is
canonicalised to the API's exact spelling before anything is written, with a note on stdout.
The mapping stays readable, the output stays exact, and it keeps working once the space is
cleaned up in WorshipTools.

*Alternative*: strip on both sides in `assign_service.py` too. Rejected — that script is
outside the scope of this change.

### 9. Service accounts are one construct with a `when` trigger

```json
"service_accounts": [
  { "person": "Media PC EGH",  "team": "Tech Team",    "role": "Media", "when": "always" },
  { "person": "Teams Worship", "team": "Worship Team", "role": "Team",  "when": "always" },
  { "person": "Ministry Team", "team": "Ministry",     "role": "Ministry",
    "when": { "column": "Ministry team", "truthy": ["ja", "optioneel"], "falsy": ["-", ""] } }
]
```

These are calendar-consumer accounts, not volunteers. They behave identically; only their
trigger differs, so the difference is data. Team/role addresses verified with
`list_members.py --roles`. Column F's full observed vocabulary is `JA`, `Ja?`, `JA?`,
`optioneel`, `Optioneel`, `-`, so matching is on the case-folded value with a trailing `?`
stripped.

*Note*: "not part of a team" describes their nature, but the assignment endpoint requires a
role UUID which `assign_service.py` resolves via team name → role name. The `team` field here
is the address of the role in the role tree, not a claim of team membership.

### 10. Assignments with identical team + role are merged

`Media PC EGH` occupies `Tech Team / Media`, the same role as the person in column N, so a
service produces two entries for it. They are merged into one assignment with two names.

*Rationale*: `assign_service.py` handles both forms, but one entry per role keeps the output
readable and diffs meaningful.

### 11. Default sheet is `Rooster <current year>`; default date range is today onward

`--list-sheets` prints every sheet with row count, date range, whether it looks like a roster
and which is the default. `--sheet` overrides. `--from` / `--to` bound the range.

If `Rooster <current year>` does not exist, the script aborts and prints the sheet list
rather than falling back to another sheet.

*Rationale*: `Rooster 2026` holds 324 dated rows back to 2022. Without a date filter most
entries would get `service_id: null`, because the service endpoint is Solr-backed and only
returns upcoming services. Not falling back keeps a missing sheet from silently producing a
roster for the wrong year.

### 12. `openpyxl` for reading

*Rationale*: it gives a real cell grid (`ws.iter_rows`), native `datetime` values for column
A, is actively maintained, and is packaged in nixpkgs. `pandas` would work but is a large
dependency for one sheet read; `odfpy` would only be relevant for ODS and requires
reconstructing the grid by hand because of `number-columns-repeated`.

Load with `data_only=True` so formula cells yield their cached value.

### 13. Read-only API use

| Method | Path | Auth | Purpose |
|---|---|---|---|
| GET | `/v1/account/{accountId}/service` | `Authorization: Bearer <weAuthToken>` | service ID per date, from `response.docs[].times[0][:10]` |
| GET | `/v1/account/{accountId}/people` | `Authorization: Bearer <weAuthToken>` | validate every `people` key against `firstName + " " + lastName` |

The token is read from `token.txt` (as `create_roster_json.py` does), with an optional first
positional argument to pass it directly, matching `assign_service.py`. Validity is checked up
front with `GET /v1/account`; on 401 the script prints the `get_token.py` instruction and
exits 1. Firestore is not touched, and no document structure changes.

### 14. Script naming: `roster_from_xlsx.py` / `roster_from_csv.py`

*Rationale*: named after the input format, symmetric, and adjacent when the directory is
listed. `create_roster_json_xlsx.py` carries redundant "json" (the output is always JSON);
one entry point with extension auto-detection would put two unrelated parsers in one file.

### 15. `mapping.json` is committed to git

Decided: the file is version-controlled, not gitignored like `config.py`. It holds volunteer
names but no credentials, and putting it in git means one file instead of two and makes
changes to the team line-ups traceable in `git log`. No `mapping.example.json` is needed.

### 16. A team member is scheduled in every role they hold

`teams` gives each member the full set of permanent Worship Team roles that WorshipTools holds
for that person, so Mark Dollekamp is scheduled for Akoestische gitaar, Drums/Cajon, Worship
Leader and Zang on the same service, and every worship leader in a team is filled in rather
than one being picked.

*Rationale*: nothing is guessed — the roles come from WorshipTools itself. Who actually leads
and who plays what is settled by the invite responses, and the roster owner prunes the extra
roles by hand before sending invites. Confirmed as the intended behaviour on 2026-08-23.

*Cost*: a visible fan-out. Team 3 produces 19 worship assignments for one service, and a
member with four roles receives four invites. The May 2026 reference range grew from 38 to 63
assignments because of this.

*Alternative*: fill only the Worship Leader role for the leaders and one instrument for
everyone else. Rejected — it requires deciding per member which instrument is "the" one, which
is exactly the guessing this design avoids elsewhere.

## Risks / Trade-offs

- **The mapping must be complete before the first useful run** → `--report-unknown` prints
  every unmapped value as a ready-to-paste `people` stub, so filling it is one pass rather
  than fifteen restarts.
- **A typo in a canonical name is accepted by the mapping but rejected by the API** →
  validate every `people` key against `GET /people` at load time and fail before any output
  is written. This is what catches the `'` vs `’` variants.
- **`teams` line-ups drift from reality** (they change per season, and roles per member are
  not recorded anywhere in the xlsx) → the expansion is visible in the generated JSON before
  anything is applied, and `--dry-run` prints it without writing a file.
- **The renamed CSV script breaks anyone's muscle memory and the flake menu** → rename and
  update `flake.nix`, `README.md` and the existing spec in the same change.
- **Reading the sheet for the current year can silently produce nothing** when the roster for
  that year has not been filled in yet → report the number of rows matched by the date
  filter, and exit non-zero when it is zero.
- **`data_only=True` returns cached formula values**, so a sheet saved by a tool that did not
  compute formulas yields `None` → column A is the only column where this matters, and a row
  without a usable date is skipped as an empty row (existing CSV behaviour).

## Migration Plan

1. Add `openpyxl` to `flake.nix`; `nix develop` picks it up.
2. `git mv create_roster_json.py roster_from_csv.py`; update `flake.nix` menu, `README.md`
   and `openspec/specs/roster-csv-to-json/spec.md`. No behaviour change, so the existing
   CSV files in the repo keep working.
3. Add `mapping.json` (plus `mapping.example.json` if the real file is kept out of git, in
   line with `config.py` / `config.example.py`).
4. Add `roster_from_xlsx.py`. Verify with `--dry-run` against `Rooster 2026` for a month
   whose result is already known (July 2026, comparable to `egh-rooster-2026-07.json`), then
   for the next unplanned month.

Rollback is a `git revert`: the new script writes only its own output file, and the API is
only read.

## Open Questions

None. The two that were open are resolved:

- **Is `mapping.json` version-controlled?** Yes — see decision 15.
- **What roles does each team member hold?** Taken from the permanent Worship Team roles in
  WorshipTools rather than supplied by hand — see decision 16. Team membership itself was
  supplied by the roster owner on 2026-08-23, replacing the earlier reconstruction from
  `egh-rooster-2026-07.json`.
