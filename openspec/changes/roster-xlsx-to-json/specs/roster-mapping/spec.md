## Purpose

Defines the mapping file that translates EGH roster shorthand into exact WorshipTools member
names, teams and roles, so that all organisation-specific knowledge lives in reviewable data
instead of in script code.

## ADDED Requirements

### Requirement: A single mapping file with named sections

The mapping SHALL be one JSON file containing the sections `columns`, `people`, `teams`,
`service_accounts` and `placeholders`, and SHALL be selectable with a `--mapping` option.

#### Scenario: Default mapping location

- **WHEN** no `--mapping` option is given
- **THEN** `mapping.json` in the working directory is used

#### Scenario: Missing mapping file

- **WHEN** the mapping file does not exist
- **THEN** the script reports the missing file and exits with a non-zero exit code before
  reading the workbook

#### Scenario: Missing required section

- **WHEN** the mapping file lacks a required section
- **THEN** the script reports which section is missing and exits with a non-zero exit code

#### Scenario: Malformed mapping file

- **WHEN** the mapping file is not valid JSON
- **THEN** the script reports the parse error including its location and exits with a non-zero
  exit code

---

### Requirement: Canonical member names are defined once

Each WorshipTools member SHALL be defined exactly once, as a key in the `people` section, and
that key SHALL be the exact member name as WorshipTools reports it. All other sections SHALL
refer to a member by that key rather than repeating the name.

#### Scenario: Reference to a defined person

- **WHEN** a `teams` or `service_accounts` entry names a person that exists as a key in
  `people`
- **THEN** the reference resolves to that person

#### Scenario: Reference to an undefined person

- **WHEN** a `teams` or `service_accounts` entry names a person that is not a key in `people`
- **THEN** the script reports the dangling reference and exits with a non-zero exit code
  before producing output

---

### Requirement: Validate canonical names against the member list

The script SHALL verify every key of the `people` section against the WorshipTools member list
obtained from `GET /v1/account/{accountId}/people`, comparing against
`firstName + " " + lastName` ignoring leading and trailing whitespace, and SHALL fail before
writing output when a key does not match.

#### Scenario: All names valid

- **WHEN** every key in `people` matches a member name
- **THEN** the script proceeds

#### Scenario: Name does not match a member

- **WHEN** a key in `people` does not match any member name, including differences in casing,
  diacritics or apostrophe characters
- **THEN** the script reports that key and exits with a non-zero exit code before writing any
  output

#### Scenario: Member name carries stray whitespace

- **WHEN** a key matches a member name only after stripping surrounding whitespace
- **THEN** the key is accepted, the member list's exact spelling is used in the output, and the
  script reports the substitution

---

### Requirement: Resolve cell values through aliases

Each person entry MAY declare a list of aliases as they appear in the roster. A cell value
SHALL be matched against the canonical name and against the aliases, ignoring surrounding
whitespace, line breaks, repeated spaces and letter casing.

#### Scenario: Alias match

- **WHEN** a cell contains `Jeffrey` and the person `Jeff Van Ark` declares that alias
- **THEN** the cell resolves to `Jeff Van Ark`

#### Scenario: Diacritic variants

- **WHEN** a cell contains a spelling variant of an alias, such as `Jaír` where the alias is
  `Jaïr`
- **THEN** the value resolves only if that variant is itself declared as an alias

#### Scenario: Whitespace and casing

- **WHEN** a cell contains a leading space, a trailing space or unexpected casing, such as
  `BErtwin` or ` Chris Reitsma`
- **THEN** the value resolves to the same person as the correctly written form

---

### Requirement: Restrict aliases to specific columns

A person entry MAY declare the columns in which it applies. A person without such a
declaration SHALL be a candidate in every column; a person with one SHALL be a candidate only
in the declared columns.

#### Scenario: Column-scoped resolution

- **WHEN** the alias `Henk` is declared for `Henk van Dijk` in the `LVD` column and for
  `Henk Kelder` in the `Muziek Leiding / Aanspreekpunt` column
- **THEN** a `Henk` in the `LVD` column resolves to `Henk van Dijk`, and a `Henk` in the
  `Muziek Leiding / Aanspreekpunt` column resolves to `Henk Kelder`

#### Scenario: Unscoped person

- **WHEN** a person declares no columns
- **THEN** its aliases resolve in every column

#### Scenario: Ambiguous alias within one column

- **WHEN** the same alias is a candidate for two different people within one column
- **THEN** the script reports the conflict and exits with a non-zero exit code, rather than
  choosing one

---

### Requirement: Define column semantics in the mapping

The `columns` section SHALL define, per roster column, how its value is interpreted: as a
worship team, as one or more people for a given team and role, as a positional list of people
for an ordered list of roles, as a flag, as a note, or as forbidden. Separators and note order
SHALL be part of that definition.

#### Scenario: Person column

- **WHEN** a column is defined with a team, a role and a separator
- **THEN** its value is split on that separator and every resolved person is placed in the
  `persons` list of one assignment for that team and role

#### Scenario: Person column with a fallback

- **WHEN** a person column also declares a fallback person
- **THEN** an unresolvable value in that column yields the fallback person instead of a
  `NOT_FOUND` entry, and the fallback must itself be defined in `people`

#### Scenario: Positional column

- **WHEN** a column is defined with an ordered list of roles
- **THEN** the value's parts are assigned to those roles in order, so that changing the
  configured order changes the resulting roles without a code change

#### Scenario: Note column

- **WHEN** a column is defined as a note with an order value and an optional prefix
- **THEN** its value appears in `notes` at that position, prefixed when a prefix is configured

#### Scenario: Forbidden column

- **WHEN** a column is defined as forbidden
- **THEN** its value never produces an assignment, and a non-empty value produces a warning

---

### Requirement: Define the worship teams and per-team roles

The `teams` section SHALL define each worship team as a list of members, each with the roles
that member fulfils within that team. A member MAY hold more than one role in a team, and MAY
hold different roles in different teams.

#### Scenario: Member with multiple roles

- **WHEN** a team member declares the roles Worship Leader and Gitaar
- **THEN** the expansion produces one assignment per role, both naming that member

#### Scenario: Same person in different teams

- **WHEN** a person appears in two teams with different roles
- **THEN** the roles used are those declared for the team that is on duty

#### Scenario: Unknown role name

- **WHEN** a declared role does not exist in the WorshipTools team it belongs to
- **THEN** `assign_service.py` reports the unknown role when the file is applied, and the
  mapping itself is not rejected for it

---

### Requirement: Define the service accounts and their triggers

The `service_accounts` section SHALL define accounts that are scheduled in addition to the
roster, each with a team, a role and a trigger. A trigger SHALL be either unconditional, or a
condition on a roster column with its own affirmative and negative value lists.

#### Scenario: Unconditional account

- **WHEN** an account declares an unconditional trigger
- **THEN** it is added to every produced entry

#### Scenario: Conditional account

- **WHEN** an account declares a condition on a column with affirmative and negative value
  lists
- **THEN** it is added only to entries whose row holds an affirmative value in that column

#### Scenario: Value not in either list

- **WHEN** the column holds a value that appears in neither the affirmative nor the negative
  list
- **THEN** the script emits a warning and does not add the account

---

### Requirement: Define the placeholder vocabulary

The `placeholders` section SHALL list the cell values that mean "nobody assigned yet". A
placeholder SHALL be matched ignoring casing and surrounding whitespace.

#### Scenario: Placeholder recognised

- **WHEN** a cell contains a value listed as a placeholder, in any casing
- **THEN** the value produces an empty `persons` list and no warning

#### Scenario: Placeholder list is empty

- **WHEN** the placeholders list is empty
- **THEN** every unresolvable value is reported as an unresolved name
