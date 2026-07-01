#!/usr/bin/env python3
"""
Schrijf blockout-datums weg voor één of meerdere personen via een JSON-bestand.

Gebruik:
    python set_unavailability.py absences.json           # merge (bestaande datums bewaren)
    python set_unavailability.py absences.json --replace # bestaande datums overschrijven

JSON-formaat:
    [
      {
        "person": "Boaz van der Toorren",
        "dates": [
          { "start": "2026-07-12", "end": "2026-07-12", "reason": "" }
        ]
      }
    ]

Leest token automatisch uit token.txt (aangemaakt door get_token.py).
"""

import argparse
import json
import sys
import urllib.request
import urllib.error

from config import ACCOUNT, ORG

BASE = 'https://api.worship.tools/v1'
TOKEN_FILE = 'token.txt'


def load_token():
    try:
        return open(TOKEN_FILE).read().strip()
    except FileNotFoundError:
        print("Geen token gevonden. Voer eerst 'python get_token.py' uit.")
        raise SystemExit(1)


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
            print("Token verlopen. Voer eerst 'python get_token.py' uit.")
            raise SystemExit(1)
        raise


def wt_put(path, token, body):
    data = json.dumps(body).encode()
    req = urllib.request.Request(
        BASE + path,
        data=data,
        headers={
            'Authorization': f'Bearer {token}',
            'Accept': 'application/json',
            'Content-Type': 'application/json',
        },
        method='PUT'
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status
    except urllib.error.HTTPError as e:
        if e.code == 401:
            print("Token verlopen. Voer eerst 'python get_token.py' uit.")
            raise SystemExit(1)
        raise


def load_json(path):
    try:
        with open(path) as f:
            data = json.load(f)
    except FileNotFoundError:
        print(f"Bestand niet gevonden: {path}")
        raise SystemExit(1)
    except json.JSONDecodeError as e:
        print(f"Ongeldig JSON-bestand: {e}")
        raise SystemExit(1)

    if not isinstance(data, list):
        print("JSON moet een array zijn van objecten met 'person' en 'dates'.")
        raise SystemExit(1)

    for i, item in enumerate(data):
        if not isinstance(item, dict) or 'person' not in item or 'dates' not in item:
            print(f"Item {i}: elk object moet een 'person' en 'dates' veld hebben.")
            raise SystemExit(1)
        if not isinstance(item['dates'], list):
            print(f"Item {i} ({item['person']}): 'dates' moet een array zijn.")
            raise SystemExit(1)

    return data


def fetch_people(token):
    data = wt_get(f'/account/{ACCOUNT}/people', token)
    people = {}
    for p in data:
        name = f"{p.get('firstName', '')} {p.get('lastName', '')}".strip()
        people[p['id']] = {
            'name': name,
            'blockoutDates': p.get('blockoutDates', []),
        }
    return people


def find_person(name, people):
    name_lower = name.strip().lower()
    for pid, p in people.items():
        if p['name'].lower() == name_lower:
            return pid, p
    return None, None


def put_blockout_dates(token, user_id, dates):
    path = f'/org/{ORG}/account/{ACCOUNT}/user/{user_id}/meta/blockout-dates'
    return wt_put(path, token, dates)


def merge_dates(existing, new_dates):
    existing_keys = {(b['start'], b['end']) for b in existing}
    merged = list(existing)
    for d in new_dates:
        if (d['start'], d['end']) not in existing_keys:
            merged.append(d)
    return merged


def main():
    parser = argparse.ArgumentParser(description='Schrijf blockout-datums weg in WorshipTools.')
    parser.add_argument('json_file', help='Pad naar het JSON-invoerbestand')
    parser.add_argument('--replace', action='store_true',
                        help='Vervang bestaande datums volledig (standaard: merge)')
    args = parser.parse_args()

    token = load_token()
    entries = load_json(args.json_file)
    people = fetch_people(token)

    available_names = sorted(p['name'] for p in people.values())
    ok = 0
    errors = 0

    for entry in entries:
        person_name = entry['person']
        new_dates = entry['dates']

        pid, person = find_person(person_name, people)
        if pid is None:
            print(f"[FOUT] Persoon niet gevonden: '{person_name}'")
            print(f"       Beschikbare namen:")
            for n in available_names:
                print(f"         {n}")
            errors += 1
            continue

        if args.replace:
            final_dates = new_dates
        else:
            final_dates = merge_dates(person['blockoutDates'], new_dates)

        status = put_blockout_dates(token, pid, final_dates)
        if status == 204:
            action = "vervangen" if args.replace else "bijgewerkt"
            print(f"[OK] {person['name']} — {action} ({len(final_dates)} datum(s))")
            ok += 1
        else:
            print(f"[FOUT] {person['name']} — onverwachte statuscode {status}")
            errors += 1

    print(f"\n{ok} geslaagd, {errors} mislukt.")
    if errors:
        raise SystemExit(1)


if __name__ == '__main__':
    main()
