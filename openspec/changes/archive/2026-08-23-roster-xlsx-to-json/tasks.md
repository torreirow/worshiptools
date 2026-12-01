## 1. Happy path and dev environment

- [x] 1.1 Define the happy-path reference case: pick July 2026 from `Rooster 2026` and record the expected output next to `egh-rooster-2026-07.json`, so every later task can be checked against it
- [x] 1.2 Add `openpyxl` to the Python package set in `flake.nix` and confirm `nix develop --command python -c "import openpyxl"` succeeds
- [x] 1.3 Verify the token flow end to end: `nix develop --command python get_token.py`, then a single `GET /v1/account` call to confirm `token.txt` is usable

## 2. Rename the CSV importer

- [x] 2.1 `git mv create_roster_json.py roster_from_csv.py` and update the usage strings inside the script
- [x] 2.2 Update the menu in `flake.nix` (line 50) to the new script name
- [x] 2.3 Update `README.md`: the usage section (around line 343) and the script table (around line 367)
- [x] 2.4 Run `roster_from_csv.py` against `egh-rooster-2026-07.csv` with `--dry-run` and confirm the output is unchanged from before the rename

## 3. Mapping file

- [x] 3.1 Write `mapping.json` with the `columns` section: team column, person columns with team/role/separator, the positional `Video Regie` column, the flag column, the note columns with their order and prefixes, and `Muziek ondersteuning` as forbidden
- [x] 3.2 Add the `placeholders` list (`ntb`, `n.t.b.`, `nog niet bekend`, `?`, `-`, `x`, `onbekend`)
- [x] 3.3 Add the `people` section for every name appearing in future rows, with aliases for the known variants (`Lid 26`, `Lid 22`/`Lid 22`, `Lid 35lo`, `Lid 06`) and `columns` scoping for the ambiguous first names (`Lid 17`, `Lid 38`, `Lid 54`, `Joshua`, `Lid 47`)
- [x] 3.4 Add the `teams` section for Team 1, Team 2 and Team 3 with each member's roles within that team
- [x] 3.5 Add the `service_accounts` section: `Media PC EGH` (Tech Team / Media, always), `Teams Worship` (Worship Team / Team, always), `Ministry Team` (Ministry / Ministry, conditional on the `Ministry team` column)
- [x] 3.6 Commit `mapping.json` to git (no example file, no gitignore entry)

## 4. Mapping loader

- [x] 4.1 Implement loading and structural validation of `mapping.json`: required sections present, valid JSON, clear error and non-zero exit on failure
- [x] 4.2 Build the alias index with column scoping, and fail on an alias that is ambiguous within one column
- [x] 4.3 Validate every `teams` and `service_accounts` person reference against the `people` keys, and fail on a dangling reference
- [x] 4.4 Validate every `people` key against `GET /v1/account/{accountId}/people` (`firstName + " " + lastName`), and fail before any output is written
- [x] 4.6 Match member names on their stripped form and canonicalise to the API's exact spelling, so a stray trailing space in WorshipTools does not need to live in the mapping
- [x] 4.5 Implement value normalisation for lookups: trim, collapse whitespace and line breaks, case-fold, strip a trailing `?` for flag values

## 5. Workbook reading

- [x] 5.1 Open the workbook with `data_only=True` and map the header row to column keys, tolerating the trailing space in `Onderwerp `
- [x] 5.2 Implement `--list-sheets`: name, row count, date range, roster indication, and which sheet is the default; exit without needing a token
- [x] 5.3 Implement sheet selection: default `Rooster <current year>`, `--sheet` override, and abort with the sheet list when the requested sheet is absent
- [x] 5.4 Implement the date filter: default today onward, `--from` / `--to` bounds, skip rows without a usable date, report the matched row count, and exit non-zero when nothing matched

## 6. Row to assignments

- [x] 6.1 Expand the team column through `teams` into one assignment per member and role; warn and produce no Worship Team assignments when the value is not a known team
- [x] 6.2 Resolve person columns: split on the configured separator, resolve each part, and collect the names into one assignment per team/role
- [x] 6.3 Resolve the positional `Video Regie` column: index 0 to Regie video, index 1 to Camera Operator, driven by the configured role order
- [x] 6.4 Emit an empty `persons` list for placeholder values, without a warning
- [x] 6.5 Emit `"NOT_FOUND: <raw value>"` plus a warning for unresolvable values, except in a column that declares a `fallback` person
- [x] 6.9 Assign the configured `fallback` person for an unresolvable value; `Spreker` falls back to `Externe Spreker`
- [x] 6.10 Reject a `fallback` that is not defined in `people`
- [x] 6.6 Warn when the forbidden `Muziek ondersteuning` column is non-empty, and produce no assignment from it
- [x] 6.7 Add the service accounts: unconditional ones on every entry, the conditional one when the flag column holds an affirmative value; warn on a flag value in neither list
- [x] 6.8 Merge assignments that share the same team and role into a single `persons` list

## 7. Entry composition and output

- [x] 7.1 Resolve each row date to a `service_id` via `GET /v1/account/{accountId}/service`; `null` plus a warning when absent, first match plus a warning listing candidates when several
- [x] 7.2 Compose `service_name` as `Team <nr> - <Spreker>`
- [x] 7.3 Compose `notes`: team line, `Dienst`, `Onderwerp`, `Projectcollecte: <value>`, `Directe Bijzonderheden`, `Indirecte bijzonderheden`, omitting empty columns without leaving blank lines
- [x] 7.4 Write the output JSON array to the input file name with a `.json` extension, or to an explicit output path

## 8. CLI and error handling

- [x] 8.1 Wire up the argument parser: input file, `--mapping`, `--sheet`, `--list-sheets`, `--from`, `--to`, `--dry-run`, `--report-unknown`
- [x] 8.2 Implement `--dry-run`: print the JSON to stdout and write no file
- [x] 8.3 Implement `--report-unknown`: print each unresolved value as a paste-ready `people` stub and write no file
- [x] 8.4 Implement token handling: read `token.txt` or accept a token argument; on a missing token print the `get_token.py` instruction and exit 1
- [x] 8.5 Implement expired-token handling: validate with `GET /v1/account` before reading the workbook, print "Token verlopen. Voer eerst 'python get_token.py' uit om te vernieuwen." and exit 1
- [x] 8.6 Print the end-of-run warning summary: every unresolved value with its row date and column name, plus the counts of entries and warnings

## 9. Verification

- [x] 9.1 Run the happy path from task 1.1: `--dry-run` over July 2026 and compare against the recorded expected output
- [x] 9.2 Verify `--list-sheets` shows all seven sheets with the correct default and marks the four non-roster sheets
- [x] 9.3 Verify the placeholder and `NOT_FOUND` paths using a row containing `Lid 47 / ntb` and a row with an unmapped name
- [x] 9.4 Verify the forbidden-column warning using an August 2026 row, where `Muziek ondersteuning` is filled
- [x] 9.5 Verify the merge behaviour: confirm a single `Tech Team / Media` assignment holding both the `Scherm` person and `Media PC EGH`
- [x] 9.6 Verify the conditional service account: a row with `JA` in the `Ministry team` column yields the Ministry assignment, a row with `-` does not
- [x] 9.8 Verify the `Externe Spreker` fallback and the stripped-name canonicalisation against the live member list
- [x] 9.7 Feed a generated file to `assign_service.py` for a single date and confirm the assignments land as expected in WorshipTools

## 10. Documentation

- [x] 10.1 Add `roster_from_xlsx.py` to the `flake.nix` menu
- [x] 10.2 Document the script and the `mapping.json` sections in `README.md`, including the maintenance loop with `--report-unknown`
- [x] 10.3 Update `CHANGELOG.md` under "## NEXT VERSION"
