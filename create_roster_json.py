#!/usr/bin/env python3
"""
Convert an EGH roster CSV to assignments JSON for assign_service.py.

Usage:
    python create_roster_json.py <roster.csv>

Output:
    <roster.json>  (same filename, .json extension)

The script looks up service IDs by date via the WorshipTools API.
Reads token from token.txt (created by get_token.py).


Options:
    --dry-run   Print JSON to stdout without writing a file.
"""

import csv
import json
import sys
import re
import urllib.request
import urllib.error
from pathlib import Path

from config import ACCOUNT

BASE = 'https://api.worship.tools/v1'
TOKEN_FILE = 'token.txt'

DUTCH_MONTHS = {
    'januari': 1, 'februari': 2, 'maart': 3, 'april': 4,
    'mei': 5, 'juni': 6, 'juli': 7, 'augustus': 8,
    'september': 9, 'oktober': 10, 'november': 11, 'december': 12,
}

# CSV column → (team name, role name)
COLUMN_MAP = [
    ('Leiding van Dienst', 'Leiding & Woord', 'Leiding van dienst'),
    ('Audio',              'Tech Team',        'Audio'),
    ('Scherm',             'Tech Team',        'Media'),
    ('Regie video',        'Tech Team',        'Regie video'),
    ('Camera Operator',    'Tech Team',        'Camera Operator'),
]

WORSHIP_LEADER_COLS = ['Worship leader1', 'Worship leader2', 'Worship leader3']


def load_token():
    try:
        return open(TOKEN_FILE).read().strip()
    except FileNotFoundError:
        print("Geen token gevonden. Voer eerst 'python get_token.py' uit.")
        sys.exit(1)


def wt_get(path, token):
    req = urllib.request.Request(
        BASE + path,
        headers={'Authorization': f'Bearer {token}', 'Accept': 'application/json'}
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        if e.code == 401:
            print("Token verlopen. Voer eerst 'python get_token.py' uit om te vernieuwen.")
            sys.exit(1)
        raise


def validate_token(token):
    """Test token validity upfront with a lightweight API call."""
    wt_get('/account', token)


def parse_date(date_str):
    """Normalize date string to YYYY-MM-DD. Returns None if unparseable."""
    date_str = date_str.strip()
    if not date_str:
        return None

    # ISO format: 2026-07-05
    if re.match(r'^\d{4}-\d{2}-\d{2}$', date_str):
        return date_str

    # Dutch text: "zondag 7 juni 2026" or "zondag 14 juni 2026"
    m = re.match(r'^\w+\s+(\d{1,2})\s+(\w+)\s+(\d{4})$', date_str, re.IGNORECASE)
    if m:
        day, month_name, year = m.group(1), m.group(2).lower(), m.group(3)
        month = DUTCH_MONTHS.get(month_name)
        if month:
            return f"{year}-{month:02d}-{int(day):02d}"

    return None


def build_member_names(token):
    """Returns set of full names in the member list."""
    people = wt_get(f'/account/{ACCOUNT}/people', token)
    return {f"{p['firstName']} {p['lastName']}" for p in people}


def build_service_map(token):
    """Returns dict: date string (YYYY-MM-DD) → list of {id, name}."""
    data = wt_get(f'/account/{ACCOUNT}/service', token)
    services = data.get('response', {}).get('docs', [])
    mapping = {}
    for s in services:
        times = s.get('times', [])
        if not times:
            continue
        date = times[0][:10]
        mapping.setdefault(date, []).append({'id': s['id'], 'name': s.get('name', '')})
    return mapping


def build_notes(row):
    """Build notes string: Team <nr> + optional lines."""
    team = row.get('Team ', '').strip() or row.get('Team', '').strip()
    lines = [f"Team {team}"]
    for field in ['Note1', 'Note2', 'Note3']:
        val = row.get(field, '').strip()
        if val:
            lines.append(val)
    projectcollecte = row.get('Projectcollecte', '').strip()
    if projectcollecte:
        # Insert after Team line (position 1) but before Note2/Note3
        # Per spec: Team, Note1, Projectcollecte, Note2, Note3
        lines = [lines[0]]
        note1 = row.get('Note1', '').strip()
        if note1:
            lines.append(note1)
        lines.append(f"Projectcollecte: {projectcollecte}")
        note2 = row.get('Note2', '').strip()
        if note2:
            lines.append(note2)
        note3 = row.get('Note3', '').strip()
        if note3:
            lines.append(note3)
    return '\n'.join(lines)


def build_assignments(row, member_names):
    """Build assignments list from CSV row."""
    assignments = []

    # Spreker — only if name is in member list
    spreker = row.get('Spreker', '').strip()
    if spreker and spreker in member_names:
        assignments.append({
            'team': 'Leiding & Woord',
            'role': 'Spreker',
            'persons': [spreker],
        })

    # Fixed single-person columns
    for col, team, role in COLUMN_MAP:
        name = row.get(col, '').strip()
        if name:
            assignments.append({'team': team, 'role': role, 'persons': [name]})

    # Worship leaders — merge into one assignment
    worship_persons = [
        row.get(col, '').strip()
        for col in WORSHIP_LEADER_COLS
        if row.get(col, '').strip()
    ]
    if worship_persons:
        assignments.append({
            'team': 'Worship Team',
            'role': 'Worship Leader',
            'persons': worship_persons,
        })

    return assignments


def main():
    args = [a for a in sys.argv[1:] if not a.startswith('--')]
    dry_run = '--dry-run' in sys.argv

    if len(args) != 1:
        print("Usage: python create_roster_json.py <roster.csv> [--dry-run]")
        sys.exit(1)

    csv_path = Path(args[0])
    if not csv_path.exists():
        print(f"Bestand niet gevonden: {csv_path}")
        sys.exit(1)

    output_path = csv_path.with_suffix('.json')

    token = load_token()

    print("Token valideren...")
    validate_token(token)
    print("  OK")

    print("Leden ophalen...")
    member_names = build_member_names(token)
    print(f"  {len(member_names)} leden geladen")

    print("Services ophalen...")
    service_map = build_service_map(token)
    print(f"  {len(service_map)} datums met services gevonden")

    results = []
    unmatched = []

    with open(csv_path, newline='', encoding='utf-8-sig') as f:
        reader = csv.DictReader(f)
        for row in reader:
            date_raw = row.get('Datum', '').strip()
            if not date_raw:
                continue  # lege rij

            date = parse_date(date_raw)
            if not date:
                print(f"  WAARSCHUWING: datum niet te parsen: '{date_raw}' — rij overgeslagen")
                continue

            # Service ID opzoeken
            matches = service_map.get(date, [])
            if not matches:
                service_id = None
                unmatched.append(date)
            elif len(matches) > 1:
                print(f"  WAARSCHUWING: meerdere services op {date}:")
                for m in matches:
                    print(f"    {m['id']}  {m['name']}")
                print(f"    → eerste gebruikt: {matches[0]['id']}")
                service_id = matches[0]['id']
            else:
                service_id = matches[0]['id']

            team = row.get('Team ', '').strip() or row.get('Team', '').strip()
            spreker = row.get('Spreker', '').strip()

            entry = {
                'date': date,
                'service_id': service_id,
                'service_name': f"Team {team} - {spreker}",
                'notes': build_notes(row),
                'assignments': build_assignments(row, member_names),
            }
            results.append(entry)

    print(f"\nDiensten verwerkt : {len(results)}")
    if unmatched:
        print(f"Niet gematcht     : {len(unmatched)} datum(s): {', '.join(unmatched)}")
        print(f"  → service_id is 'null'; voeg handmatig toe of maak de dienst aan via copy_service.py")

    if dry_run:
        print("\n--- DRY RUN: geen bestand geschreven ---\n")
        print(json.dumps(results, ensure_ascii=False, indent=2))
    else:
        with open(output_path, 'w', encoding='utf-8') as f:
            json.dump(results, f, ensure_ascii=False, indent=2)
        print(f"Output            : {output_path}")


if __name__ == '__main__':
    main()
