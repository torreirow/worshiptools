## Purpose

Converts a roster sheet from the EGH `Sprekersrooster EGH.xlsx` workbook into the
assignments-JSON file that `assign_service.py` consumes, resolving roster shorthand into
exact WorshipTools member names via a mapping file and reporting every value it could not
resolve.

## ADDED Requirements

### Requirement: Read a roster sheet and write assignments JSON

The script `roster_from_xlsx.py` SHALL read one sheet of an xlsx roster workbook and write a
JSON file in the format accepted by `assign_service.py`: a JSON array of entries, each with
`date`, `service_id`, `service_name`, `notes` and `assignments`, where every assignment has
`team`, `role` and `persons`.

#### Scenario: Successful run

- **WHEN** the script is called with a valid xlsx file, a valid mapping file and a valid token
- **THEN** it writes a JSON file containing one entry per roster row within the selected date range

#### Scenario: Output file name

- **WHEN** no output path is given
- **THEN** the output file is the input file name with a `.json` extension

#### Scenario: Rows without a usable date are skipped

- **WHEN** a row's date column is empty or does not contain a date value
- **THEN** the row is ignored without an error

#### Scenario: The output requires no changes to the assigning script

- **WHEN** the generated JSON is passed to `assign_service.py`
- **THEN** it is accepted without modification to that script

---

### Requirement: List the available sheets

The script SHALL provide a `--list-sheets` option that prints every sheet in the workbook with
its row count, the date range it covers, whether it looks like a roster sheet, and which sheet
is the default.

#### Scenario: Listing sheets

- **WHEN** the script is called with `--list-sheets`
- **THEN** it prints one line per sheet with name, row count, date range and roster indication,
  marks the default sheet, and exits without reading a token or writing output

#### Scenario: Non-roster sheets are marked

- **WHEN** a sheet does not contain the expected roster header columns
- **THEN** it is listed but marked as not being a roster sheet

---

### Requirement: Select the sheet to process

The script SHALL default to the sheet named `Rooster <current year>` and SHALL accept a
`--sheet` option to select another sheet by name.

#### Scenario: Default sheet

- **WHEN** no `--sheet` option is given and the current year is 2026
- **THEN** the sheet `Rooster 2026` is processed

#### Scenario: Explicit sheet

- **WHEN** `--sheet "Rooster 2027"` is given
- **THEN** that sheet is processed instead of the default

#### Scenario: Default sheet does not exist

- **WHEN** the sheet `Rooster <current year>` is not present in the workbook
- **THEN** the script prints the list of available sheets and exits with a non-zero exit code,
  without falling back to another sheet

#### Scenario: Named sheet does not exist

- **WHEN** `--sheet` names a sheet that is not present in the workbook
- **THEN** the script prints the list of available sheets and exits with a non-zero exit code

---

### Requirement: Filter rows by date range

The script SHALL process only rows whose date falls within the selected range, defaulting to
today and later, and SHALL accept `--from` and `--to` options in `YYYY-MM-DD` form to bound
that range.

#### Scenario: Default range

- **WHEN** no `--from` or `--to` is given
- **THEN** only rows with a date on or after today are processed

#### Scenario: Bounded range

- **WHEN** `--from 2026-09-01 --to 2026-09-30` is given
- **THEN** only rows within that range are processed, regardless of today's date

#### Scenario: No rows in range

- **WHEN** the date filter matches no rows
- **THEN** the script reports that no rows matched and exits with a non-zero exit code

#### Scenario: Row count is reported

- **WHEN** the script has applied the date filter
- **THEN** it reports how many rows were matched before producing output

---

### Requirement: Resolve each date to a service ID

The script SHALL look up the service for each row date via
`GET /v1/account/{accountId}/service` by comparing the row date to `times[0]` of each service.

#### Scenario: Date found

- **WHEN** a service exists whose `times[0]` date equals the row date
- **THEN** that service's `id` is used as `service_id` in the entry

#### Scenario: Date not found

- **WHEN** no service exists for the row date
- **THEN** the entry gets `"service_id": null` and the script emits a warning

#### Scenario: Multiple services on one date

- **WHEN** more than one service has the row date
- **THEN** the script uses the first match and emits a warning listing all candidates

---

### Requirement: Expand the worship team from the team column

The script SHALL use the value of the `Muziek Leiding / Aanspreekpunt` column to determine
which worship team is on duty, and SHALL expand that team through the mapping file into one
assignment per member and per role that member holds in that team.

#### Scenario: Recognised team

- **WHEN** the column contains `Team 2` and the mapping defines Team 2 as Henk Kelder
  (Worship Leader, Gitaar) and Jan Peter Kelder (Piano)
- **THEN** the entry contains Worship Team assignments for Worship Leader and Gitaar with
  Henk Kelder, and Piano with Jan Peter Kelder

#### Scenario: Unrecognised team value

- **WHEN** the column contains a value that is not a team defined in the mapping
- **THEN** no Worship Team assignments are produced for that row and the script emits a warning

#### Scenario: Empty team column

- **WHEN** the column is empty
- **THEN** no Worship Team assignments are produced for that row and the script emits a warning

---

### Requirement: Report use of the forbidden column

The script SHALL treat the `Muziek ondersteuning` column as forbidden by procedure: its
content SHALL NOT produce assignments, and a non-empty value SHALL produce a warning.

#### Scenario: Forbidden column is filled

- **WHEN** the `Muziek ondersteuning` column contains a value
- **THEN** the script emits a warning naming the row date and the value, and produces no
  assignment from it

#### Scenario: Forbidden column is empty

- **WHEN** the `Muziek ondersteuning` column is empty
- **THEN** no warning is emitted

---

### Requirement: Split cells containing multiple people

The script SHALL split cell values on the separators configured for that column and resolve
each part independently.

#### Scenario: Positional cell

- **WHEN** the `Video Regie` cell contains `Robert / Joshua` and the mapping configures the
  positional roles as Regie video followed by Camera Operator
- **THEN** Robert is assigned to `Tech Team / Regie video` and Joshua to
  `Tech Team / Camera Operator`

#### Scenario: Positional cell with a missing second value

- **WHEN** the `Video Regie` cell contains `Robert / ntb`
- **THEN** Robert is assigned to Regie video and the Camera Operator assignment has an empty
  `persons` list

#### Scenario: Non-positional cell with several people

- **WHEN** the `Scherm` cell contains `Boaz/Wouter`
- **THEN** both resolved names appear in the `persons` list of a single
  `Tech Team / Media` assignment

---

### Requirement: Distinguish placeholders from unresolved values

The script SHALL treat a cell value listed as a placeholder in the mapping as "nobody assigned
yet" and SHALL treat any other unresolvable value as an unresolved name.

#### Scenario: Placeholder value

- **WHEN** a cell contains a value listed in the mapping's placeholders, such as `ntb` or `?`
- **THEN** the corresponding assignment has an empty `persons` list and no warning is emitted

#### Scenario: Unresolved name

- **WHEN** a cell contains a name that the mapping cannot resolve
- **THEN** the corresponding assignment contains `"NOT_FOUND: <original cell value>"` in
  `persons` and the script emits a warning

#### Scenario: Warning summary

- **WHEN** the run finishes and at least one value could not be resolved
- **THEN** the script prints a summary listing each unresolved value with its row date and
  column name

#### Scenario: Placeholders never reach the API

- **WHEN** an entry contains an assignment with an empty `persons` list
- **THEN** passing the file to `assign_service.py` performs no assignment call for that role

---

### Requirement: Fall back to a configured person for a column

A column MAY declare a fallback person. For such a column an unresolvable value SHALL be
assigned to that fallback instead of producing a `NOT_FOUND` entry or a warning. The `Spreker`
column SHALL use this so external speakers are scheduled as `Externe Spreker`.

#### Scenario: Speaker is a member

- **WHEN** the `Spreker` cell resolves to a member through the mapping
- **THEN** a `Leiding & Woord / Spreker` assignment is produced for that member

#### Scenario: Speaker is external

- **WHEN** the `Spreker` cell contains a name the mapping cannot resolve
- **THEN** the `Leiding & Woord / Spreker` assignment names the configured fallback person, no
  warning is emitted, and the raw value is still used in the service name

#### Scenario: Fallback is not defined

- **WHEN** a column declares a fallback that is not a key in the mapping's `people` section
- **THEN** the script reports it and exits with a non-zero exit code before producing output

---

### Requirement: Match member names on their stripped form

The script SHALL compare person keys to the member list ignoring leading and trailing
whitespace, and SHALL write the member list's exact spelling into the output so that
`assign_service.py` resolves it.

#### Scenario: Member name carries stray whitespace

- **WHEN** the member list contains `"Melenie van Dijk-Jobben "` and the mapping key is
  `"Melenie van Dijk-Jobben"`
- **THEN** the key is accepted, the output uses the member list's exact spelling including the
  trailing space, and the script reports that it did so

#### Scenario: Whitespace is later cleaned up

- **WHEN** the stray whitespace is removed in WorshipTools so both spellings are identical
- **THEN** the same mapping continues to work without an edit

---

### Requirement: Schedule the service accounts

The script SHALL add the service accounts defined in the mapping to every entry according to
their trigger: unconditionally, or conditionally on the value of a column.

#### Scenario: Unconditional service accounts

- **WHEN** an entry is produced
- **THEN** it contains assignments for every service account whose trigger is unconditional

#### Scenario: Ministry column is affirmative

- **WHEN** the `Ministry team` column contains a value listed as affirmative, such as `JA`,
  `Ja?` or `optioneel`, in any casing and with or without a trailing question mark
- **THEN** the entry contains the assignment configured for that condition

#### Scenario: Ministry column is negative or empty

- **WHEN** the `Ministry team` column is empty or contains a value listed as negative, such
  as `-`
- **THEN** no assignment is produced for that condition

---

### Requirement: Compose the service name and notes

The script SHALL compose `service_name` from the team number and the speaker as
`Team <nr> - <Spreker>`, and SHALL compose `notes` from the team number followed by the
roster's descriptive columns in a fixed order, with the two "bijzonderheden" columns last.

#### Scenario: Service name

- **WHEN** the team column contains `Team 2` and the speaker column contains `Arjen Verboom`
- **THEN** `service_name` is `Team 2 - Arjen Verboom`

#### Scenario: Notes order

- **WHEN** a row has values in the `Dienst`, `Onderwerp`, `Projectcollecte voor:`,
  `Directe Bijzonderheden` and `Indirecte bijzonderheden` columns
- **THEN** `notes` contains, on separate lines and in this order: the team line, `Dienst`,
  `Onderwerp`, the project collection prefixed with `Projectcollecte: `,
  `Directe Bijzonderheden`, `Indirecte bijzonderheden`

#### Scenario: Empty descriptive columns are omitted

- **WHEN** one of the descriptive columns is empty
- **THEN** no line is produced for it and no blank line appears in `notes`

---

### Requirement: Merge assignments that share a team and role

The script SHALL produce at most one assignment per combination of `team` and `role` per
entry, merging the people involved into a single `persons` list.

#### Scenario: Service account shares a role with a volunteer

- **WHEN** the `Scherm` column resolves to László Schouten and a service account is also
  configured for `Tech Team / Media`
- **THEN** the entry contains a single `Tech Team / Media` assignment whose `persons` list
  holds both names

---

### Requirement: Only read from the API

The script SHALL make read-only API calls: service lookup and member listing. It SHALL NOT
create, modify or delete assignments, service metadata or Firestore documents.

#### Scenario: No write calls

- **WHEN** the script runs to completion
- **THEN** it has issued only GET requests, and all writing is left to `assign_service.py`

#### Scenario: Token missing

- **WHEN** `token.txt` does not exist and no token is passed as an argument
- **THEN** the script prints an instruction to run `get_token.py` and exits with exit code 1

#### Scenario: Token expired

- **WHEN** the token is expired
- **THEN** the script reports this at startup, before reading the workbook, and exits with
  exit code 1

---

### Requirement: Dry-run mode

The script SHALL provide a `--dry-run` option that prints the resulting JSON to stdout without
writing a file.

#### Scenario: Dry run

- **WHEN** the script is called with `--dry-run`
- **THEN** the JSON is printed to stdout and no output file is created or overwritten

---

### Requirement: Report unmapped values as mapping stubs

The script SHALL provide a `--report-unknown` option that lists every value it could not
resolve as an entry ready to be added to the mapping file.

#### Scenario: Reporting unknown values

- **WHEN** the script is called with `--report-unknown`
- **THEN** it prints each unresolved value in the mapping file's own format, grouped so the
  output can be pasted into the mapping file, and writes no output file
