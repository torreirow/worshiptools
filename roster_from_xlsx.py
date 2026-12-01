#!/usr/bin/env python3
"""
Convert an EGH roster sheet from xlsx to assignments JSON for assign_service.py.

Usage:
    python roster_from_xlsx.py <rooster.xlsx>
    python roster_from_xlsx.py --list-sheets <rooster.xlsx>
    python roster_from_xlsx.py <rooster.xlsx> --sheet "Rooster 2027" --from 2027-01-01

Output:
    <rooster.json>  (same filename, .json extension) or --out <path>

All roster shorthand (first names, team numbers, column semantics) is resolved
through mapping.json. Unknown names end up in the output as
"NOT_FOUND: <raw value>" plus a warning, so nothing is ever guessed. A column may
declare a fallback person instead; the Spreker column falls back to the
"Externe Spreker" account, because external speakers are not members.

This script only reads from the API (service lookup + member list). All writing
is done by assign_service.py.

Options:
    --list-sheets       Show all sheets with row count, date range and the default.
    --sheet NAME        Sheet to process (default: "Rooster <current year>").
    --from YYYY-MM-DD   First date to include (default: today).
    --to YYYY-MM-DD     Last date to include (default: no limit).
    --mapping PATH      Mapping file (default: mapping.json).
    --out PATH          Output file (default: input name with .json).
    --dry-run           Print JSON to stdout, write no file.
    --report-unknown    Print mapping stubs for unresolved values. Works offline.
"""

import argparse
import json
import re
import sys
import unicodedata
import urllib.error
import urllib.request
from datetime import date, datetime
from pathlib import Path

import openpyxl

from config import ACCOUNT

BASE = 'https://api.worship.tools/v1'
TOKEN_FILE = 'token.txt'
DEFAULT_MAPPING = 'mapping.json'

# Columns every roster sheet has; used to tell a roster sheet from a scratch sheet.
ROSTER_MARKERS = ['Spreker', 'LVD', 'Geluid', 'Scherm', 'Video Regie']

REQUIRED_SECTIONS = ['columns', 'people', 'teams', 'service_accounts', 'placeholders']


# --------------------------------------------------------------------------- API

def load_token(argv_token=None):
    if argv_token:
        return argv_token
    try:
        return open(TOKEN_FILE).read().strip()
    except FileNotFoundError:
        die("Geen token gevonden. Voer eerst 'python get_token.py' uit.")


def wt_get(path, token):
    req = urllib.request.Request(
        BASE + path,
        headers={'Authorization': f'Bearer {token}', 'Accept': 'application/json'}
    )
    try:
        with urllib.request.urlopen(req, timeout=15) as r:
            return json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        if e.code == 401:
            die("Token verlopen. Voer eerst 'python get_token.py' uit om te vernieuwen.")
        raise


def validate_token(token):
    """Fail fast, before reading the workbook."""
    wt_get('/account', token)


def fetch_member_names(token):
    people = wt_get(f'/account/{ACCOUNT}/people', token)
    return {f"{p['firstName']} {p['lastName']}" for p in people}


def fetch_service_map(token):
    """date (YYYY-MM-DD) -> list of {id, name}"""
    data = wt_get(f'/account/{ACCOUNT}/service', token)
    mapping = {}
    for s in data.get('response', {}).get('docs', []):
        times = s.get('times') or []
        if not times:
            continue
        mapping.setdefault(times[0][:10], []).append({'id': s['id'], 'name': s.get('name', '')})
    return mapping


# ------------------------------------------------------------------- text helpers

def die(message):
    print(f"ERROR: {message}", file=sys.stderr)
    sys.exit(1)


def norm(value):
    """Lookup key: NFC, unified apostrophes, collapsed whitespace, case-folded.

    Diacritics are deliberately kept: 'Lid 22' and 'Lid 22' are different keys, so
    every spelling that occurs in the roster has to be declared as an alias.
    """
    if value is None:
        return ''
    s = unicodedata.normalize('NFC', str(value))
    s = s.replace('’', "'").replace('‘', "'").replace('ʼ', "'")
    s = re.sub(r'\s+', ' ', s).strip()
    return s.casefold()


def cell_text(value):
    """Human-readable cell value: collapsed whitespace, original casing."""
    if value is None:
        return ''
    return re.sub(r'\s+', ' ', str(value)).strip()


def flag_value(value):
    """Normalise a flag cell: 'JA?' -> 'ja', 'Optioneel' -> 'optioneel'."""
    return norm(value).rstrip('?').strip()


def split_cell(text, separators):
    if not separators:
        return [text] if text else []
    parts = re.split('[' + re.escape(separators) + ']', text)
    return [p.strip() for p in parts if p.strip()]


# ----------------------------------------------------------------------- mapping

class Mapping:
    def __init__(self, data, path):
        self.path = path
        self.columns = data['columns']
        self.people = {k: v for k, v in data['people'].items() if not k.startswith('_')}
        self.teams = {k: v for k, v in data['teams'].items() if not k.startswith('_')}
        self.service_accounts = data['service_accounts']
        self.placeholders = {norm(p) for p in data['placeholders']}
        self._alias_index = {}   # (column|None, normkey) -> canonical name
        self._build_alias_index()
        self._check_references()

    @classmethod
    def load(cls, path):
        try:
            with open(path) as f:
                data = json.load(f)
        except FileNotFoundError:
            die(f"Mapping-bestand niet gevonden: {path}")
        except json.JSONDecodeError as e:
            die(f"Mapping-bestand is geen geldige JSON ({path}): {e}")
        missing = [s for s in REQUIRED_SECTIONS if s not in data]
        if missing:
            die(f"Mapping-bestand mist secties: {', '.join(missing)}")
        return cls(data, path)

    def _build_alias_index(self):
        errors = []
        for canonical, spec in self.people.items():
            keys = [canonical] + list(spec.get('aliases', []))
            scopes = spec.get('columns') or [None]
            for scope in scopes:
                for key in keys:
                    slot = (scope, norm(key))
                    existing = self._alias_index.get(slot)
                    if existing and existing != canonical:
                        where = f"kolom '{scope}'" if scope else 'alle kolommen'
                        errors.append(
                            f"alias '{key}' in {where} verwijst zowel naar "
                            f"'{existing}' als naar '{canonical}'")
                    else:
                        self._alias_index[slot] = canonical
        if errors:
            die("Ambigue aliassen in de mapping:\n  " + "\n  ".join(sorted(set(errors))))

    def _check_references(self):
        dangling = []
        for column, spec in self.columns.items():
            fallback = spec.get('fallback')
            if fallback and fallback not in self.people:
                dangling.append(f"columns/{column} fallback: '{fallback}'")
        for team, members in self.teams.items():
            for m in members:
                if m['person'] not in self.people:
                    dangling.append(f"teams/{team}: '{m['person']}'")
        for acc in self.service_accounts:
            if acc['person'] not in self.people:
                dangling.append(f"service_accounts: '{acc['person']}'")
        if dangling:
            die("Verwijzingen naar personen die niet in 'people' staan:\n  "
                + "\n  ".join(dangling))

    def validate_against_members(self, member_names):
        """Check every person key, then canonicalise to the API's exact spelling.

        WorshipTools sometimes stores a name with a stray leading or trailing space
        (e.g. lastName 'van Achternaam '). assign_service.py matches on the raw
        'firstName lastName', so the output has to carry that exact string, while the
        mapping should stay readable. Matching on the stripped form covers both, and
        keeps working once the space is cleaned up in WorshipTools.
        """
        by_stripped = {n.strip(): n for n in member_names}
        unknown, renames = [], {}
        for person in self.people:
            if person in member_names:
                continue
            exact = by_stripped.get(person.strip())
            if exact is None:
                unknown.append(person)
            else:
                renames[person] = exact
        if unknown:
            die("Namen in de mapping bestaan niet in de WorshipTools ledenlijst "
                "(match op 'firstName lastName'):\n  "
                + "\n  ".join(sorted(unknown))
                + "\nControleer spelling, hoofdletters, diakrieten en apostrof (' vs ’).")
        if renames:
            self._apply_renames(renames)
            for old_name, new_name in sorted(renames.items()):
                print(f"  let op: '{old_name}' wordt uitgevoerd als {new_name!r} "
                      f"(WorshipTools heeft daar witruimte in de naam staan)")

    def _apply_renames(self, renames):
        """Point every reference at the API's exact spelling."""
        for old_name, new_name in renames.items():
            self.people[new_name] = self.people.pop(old_name)
        for slot, canonical in list(self._alias_index.items()):
            if canonical in renames:
                self._alias_index[slot] = renames[canonical]
        for members in self.teams.values():
            for member in members:
                if member['person'] in renames:
                    member['person'] = renames[member['person']]
        for acc in self.service_accounts:
            if acc['person'] in renames:
                acc['person'] = renames[acc['person']]

    def resolve(self, value, column):
        """-> ('person', name) | ('placeholder', raw) | ('unknown', raw)"""
        raw = cell_text(value)
        key = norm(raw)
        if not key:
            return ('placeholder', raw)
        if key in self.placeholders:
            return ('placeholder', raw)
        for slot in ((column, key), (None, key)):
            if slot in self._alias_index:
                return ('person', self._alias_index[slot])
        return ('unknown', raw)

    def team_key(self, value):
        """Match the team column value to a teams key, case-insensitively."""
        key = norm(value)
        for name in self.teams:
            if norm(name) == key:
                return name
        return None

    def columns_of_kind(self, kind):
        return {name: spec for name, spec in self.columns.items()
                if spec.get('kind') == kind}


# ------------------------------------------------------------------------ sheets

def header_map(ws):
    """header text -> column index (0-based), for the first row."""
    out = {}
    for idx, cell in enumerate(ws[1]):
        if cell.value not in (None, ''):
            out[str(cell.value)] = idx
    return out


def sheet_dates(ws):
    dates = []
    for row in ws.iter_rows(min_row=2, max_col=1, values_only=True):
        if isinstance(row[0], datetime):
            dates.append(row[0].date())
        elif isinstance(row[0], date):
            dates.append(row[0])
    return dates


def is_roster_sheet(ws):
    headers = set(header_map(ws))
    return sum(1 for m in ROSTER_MARKERS if m in headers) >= 3


def default_sheet_name():
    return f"Rooster {date.today().year}"


def print_sheet_list(wb, path):
    default = default_sheet_name()
    print(f"Sheets in {path}:\n")
    print(f"  {'SHEET':<18} {'RIJEN':>6}  {'DATUMBEREIK':<25} {'ROOSTER?':<9}")
    for name in wb.sheetnames:
        ws = wb[name]
        dates = sheet_dates(ws)
        rng = f"{min(dates)} → {max(dates)}" if dates else "—"
        roster = 'ja' if is_roster_sheet(ws) else 'nee'
        marker = '  ← default' if name == default else ''
        print(f"  {name:<18} {ws.max_row:>6}  {rng:<25} {roster:<9}{marker}")
    print(f"\n  Default = \"Rooster <huidig jaar>\" ({default}); "
          f"overschrijf met --sheet \"<naam>\".")
    if default not in wb.sheetnames:
        print(f"  Let op: '{default}' bestaat niet in dit bestand.")


def select_sheet(wb, requested, path):
    name = requested or default_sheet_name()
    if name not in wb.sheetnames:
        reason = ("Opgegeven sheet" if requested else
                  f"Standaard-sheet voor het huidige jaar ({name})")
        print(f"ERROR: {reason} bestaat niet: '{name}'\n", file=sys.stderr)
        print_sheet_list(wb, path)
        sys.exit(1)
    return wb[name]


# ----------------------------------------------------------------- row -> entry

class Warnings:
    def __init__(self):
        self.items = []      # (date, column, message)
        self.unknown = []    # (date, column, raw value)

    def add(self, when, column, message):
        self.items.append((when, column, message))

    def add_unknown(self, when, column, raw):
        self.unknown.append((when, column, raw))
        self.items.append((when, column, f"onbekende naam '{raw}'"))

    def __len__(self):
        return len(self.items)


def add_persons(assignments, team, role, persons):
    """Append, merging into an existing assignment with the same team+role."""
    for a in assignments:
        if a['team'] == team and a['role'] == role:
            for p in persons:
                if p not in a['persons']:
                    a['persons'].append(p)
            return
    assignments.append({'team': team, 'role': role, 'persons': list(persons)})


def resolve_parts(mapping, raw_text, column, spec, when, warnings):
    """Resolve a cell into a list of names, tracking placeholders and unknowns."""
    names = []
    for part in split_cell(raw_text, spec.get('split', '')):
        kind, value = mapping.resolve(part, column)
        if kind == 'person':
            names.append(value)
        elif kind == 'unknown':
            fallback = spec.get('fallback')
            if fallback:
                if fallback not in names:
                    names.append(fallback)
                continue
            warnings.add_unknown(when, column, value)
            names.append(f"NOT_FOUND: {value}")
    return names


def build_assignments(mapping, row, headers, when, warnings):
    assignments = []

    # 1. Worship team from the team column — the entry point.
    team_column, team_name = None, None
    for column in mapping.columns_of_kind('team'):
        team_column = column
        raw = cell_text(row[headers[column]]) if column in headers else ''
        team_name = mapping.team_key(raw)
        if team_name is None:
            label = f"'{raw}'" if raw else 'leeg'
            warnings.add(when, column,
                         f"{label} is geen bekend team; geen Worship Team-bezetting")
        else:
            for member in mapping.teams[team_name]:
                for role in member['roles']:
                    add_persons(assignments, 'Worship Team', role, [member['person']])

    # 2. Forbidden columns.
    for column in mapping.columns_of_kind('forbidden'):
        if column in headers and cell_text(row[headers[column]]):
            warnings.add(when, column,
                         f"kolom is procedureel niet in gebruik, waarde genegeerd: "
                         f"'{cell_text(row[headers[column]])}'")

    # 3. Single-role person columns.
    for column, spec in mapping.columns_of_kind('persons').items():
        if column not in headers:
            continue
        raw = cell_text(row[headers[column]])
        if not raw:
            continue
        names = resolve_parts(mapping, raw, column, spec, when, warnings)
        add_persons(assignments, spec['team'], spec['role'], names)

    # 4. Positional columns (Video Regie).
    for column, spec in mapping.columns_of_kind('positional').items():
        if column not in headers:
            continue
        raw = cell_text(row[headers[column]])
        if not raw:
            continue
        parts = split_cell(raw, spec.get('split', ''))
        roles = spec['roles']
        if len(parts) > len(roles):
            warnings.add(when, column,
                         f"{len(parts)} namen voor {len(roles)} rollen in '{raw}'; "
                         f"extra namen genegeerd")
        for index, part in enumerate(parts[:len(roles)]):
            kind, value = mapping.resolve(part, column)
            if kind == 'person':
                add_persons(assignments, spec['team'], roles[index], [value])
            elif kind == 'placeholder':
                add_persons(assignments, spec['team'], roles[index], [])
            else:
                warnings.add_unknown(when, column, value)
                add_persons(assignments, spec['team'], roles[index],
                            [f"NOT_FOUND: {value}"])

    # 5. Service accounts.
    for acc in mapping.service_accounts:
        when_spec = acc['when']
        if when_spec == 'always':
            add_persons(assignments, acc['team'], acc['role'], [acc['person']])
            continue
        column = when_spec['column']
        raw = cell_text(row[headers[column]]) if column in headers else ''
        value = flag_value(raw)
        truthy = [norm(v) for v in when_spec.get('truthy', [])]
        falsy = [norm(v) for v in when_spec.get('falsy', [])] + ['']
        if value in truthy:
            add_persons(assignments, acc['team'], acc['role'], [acc['person']])
        elif value not in falsy:
            warnings.add(when, column,
                         f"'{raw}' staat niet in truthy of falsy; "
                         f"'{acc['person']}' niet toegevoegd")

    return assignments, team_name


def build_notes(mapping, row, headers, team_name):
    lines = []
    if team_name:
        lines.append(team_name)
    notes = sorted(mapping.columns_of_kind('note').items(),
                   key=lambda kv: kv[1].get('order', 0))
    for column, spec in notes:
        if column not in headers:
            continue
        value = cell_text(row[headers[column]])
        if value:
            lines.append(spec.get('prefix', '') + value)
    return '\n'.join(lines)


def build_service_name(mapping, row, headers, team_name):
    speaker = ''
    for column, spec in mapping.columns_of_kind('persons').items():
        if spec.get('role') == 'Spreker' and column in headers:
            speaker = cell_text(row[headers[column]])
    if team_name and speaker:
        return f"{team_name} - {speaker}"
    return team_name or speaker


# --------------------------------------------------------------------------- main

def parse_args():
    p = argparse.ArgumentParser(
        description='Convert an EGH roster sheet from xlsx to assignments JSON.')
    p.add_argument('xlsx', help='roster workbook')
    p.add_argument('--list-sheets', action='store_true',
                   help='show all sheets with row count, date range and the default')
    p.add_argument('--sheet', help='sheet to process (default: "Rooster <current year>")')
    p.add_argument('--from', dest='date_from', help='first date to include (YYYY-MM-DD)')
    p.add_argument('--to', dest='date_to', help='last date to include (YYYY-MM-DD)')
    p.add_argument('--mapping', default=DEFAULT_MAPPING,
                   help=f'mapping file (default: {DEFAULT_MAPPING})')
    p.add_argument('--out', help='output file (default: input name with .json)')
    p.add_argument('--dry-run', action='store_true',
                   help='print JSON to stdout, write no file')
    p.add_argument('--report-unknown', action='store_true',
                   help='print mapping stubs for unresolved values (works offline)')
    p.add_argument('--token', help='weAuthToken (default: read token.txt)')
    return p.parse_args()


def parse_date_arg(value, label):
    if not value:
        return None
    try:
        return datetime.strptime(value, '%Y-%m-%d').date()
    except ValueError:
        die(f"{label} moet de vorm YYYY-MM-DD hebben, niet '{value}'")


def print_unknown_report(warnings):
    if not warnings.unknown:
        print("Geen onbekende waarden gevonden.")
        return
    by_value = {}
    for when, column, raw in warnings.unknown:
        by_value.setdefault(raw, set()).add(column)
    print(f"{len(by_value)} onbekende waarde(n). Stubs voor de 'people' sectie "
          f"van de mapping:\n")
    for raw in sorted(by_value):
        columns = json.dumps(sorted(by_value[raw]), ensure_ascii=False)
        print(f'    "<WorshipTools naam voor {raw}>": '
              f'{{ "aliases": [{json.dumps(raw, ensure_ascii=False)}], '
              f'"columns": {columns} }},')


def print_warning_summary(warnings):
    if not warnings:
        return
    print(f"\n⚠ {len(warnings)} waarschuwing(en):", file=sys.stderr)
    for when, column, message in warnings.items:
        print(f"   {when}  {column:<32} {message}", file=sys.stderr)
    if warnings.unknown:
        print("   → vul de onbekende namen aan in de mapping "
              "(stubs via --report-unknown)", file=sys.stderr)


def main():
    args = parse_args()
    xlsx_path = Path(args.xlsx)
    if not xlsx_path.exists():
        die(f"Bestand niet gevonden: {xlsx_path}")

    workbook = openpyxl.load_workbook(xlsx_path, data_only=True)

    if args.list_sheets:
        print_sheet_list(workbook, xlsx_path)
        return

    mapping = Mapping.load(args.mapping)
    offline = args.report_unknown

    service_map = {}
    if not offline:
        token = load_token(args.token)
        print("Token valideren...")
        validate_token(token)
        print("  OK")
        print("Namen in de mapping controleren tegen de ledenlijst...")
        mapping.validate_against_members(fetch_member_names(token))
        print(f"  OK ({len(mapping.people)} namen)")
        service_map = fetch_service_map(token)
        print(f"  {len(service_map)} diensten met datum gevonden")

    sheet = select_sheet(workbook, args.sheet, xlsx_path)
    headers = header_map(sheet)
    date_from = parse_date_arg(args.date_from, '--from') or date.today()
    date_to = parse_date_arg(args.date_to, '--to')
    print(f"Sheet '{sheet.title}', datums vanaf {date_from}"
          + (f" tot en met {date_to}" if date_to else ""))

    warnings = Warnings()
    entries = []
    for row in sheet.iter_rows(min_row=2, max_col=sheet.max_column):
        cells = [c.value for c in row]
        raw_date = cells[0]
        if isinstance(raw_date, datetime):
            row_date = raw_date.date()
        elif isinstance(raw_date, date):
            row_date = raw_date
        else:
            continue
        if row_date < date_from or (date_to and row_date > date_to):
            continue

        when = row_date.isoformat()
        assignments, team_name = build_assignments(mapping, cells, headers, when, warnings)
        entry = {
            'date': when,
            'service_id': None,
            'service_name': build_service_name(mapping, cells, headers, team_name),
            'notes': build_notes(mapping, cells, headers, team_name),
            'assignments': assignments,
        }
        candidates = service_map.get(when, [])
        if len(candidates) == 1:
            entry['service_id'] = candidates[0]['id']
        elif len(candidates) > 1:
            entry['service_id'] = candidates[0]['id']
            names = ', '.join(f"{c['name']} ({c['id']})" for c in candidates)
            warnings.add(when, 'service', f"{len(candidates)} diensten op deze datum: {names}")
        elif not offline:
            warnings.add(when, 'service', 'geen dienst gevonden voor deze datum')
        entries.append(entry)

    print(f"  {len(entries)} rij(en) binnen het datumbereik")
    if not entries:
        print_warning_summary(warnings)
        die("Geen rijen binnen het datumbereik; niets te doen.")

    if args.report_unknown:
        print()
        print_unknown_report(warnings)
        return

    payload = json.dumps(entries, indent=2, ensure_ascii=False)
    if args.dry_run:
        print()
        print(payload)
    else:
        out_path = Path(args.out) if args.out else xlsx_path.with_suffix('.json')
        out_path.write_text(payload + '\n')
        print(f"  geschreven: {out_path}")

    print_warning_summary(warnings)


if __name__ == '__main__':
    main()
