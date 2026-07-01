#!/usr/bin/env python3
"""
Toon alle leden van de EGH organisatie met naam.

Gebruik:
    python list_members.py               # toon alleen namen
    python list_members.py --roles       # toon ook toegewezen team/rollen

Leest token automatisch uit token.txt (aangemaakt door get_token.py).
"""

import argparse
import json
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


def build_role_lookup(token):
    teams = wt_get(f'/account/{ACCOUNT}/meta/roles', token)
    lookup = {}
    for team in teams:
        for role in team.get('roles', []):
            lookup[role['id']] = (team['name'], role['name'])
    return lookup


def fetch_person_roles(person_id, token):
    data = wt_get(f'/org/{ORG}/account/{ACCOUNT}/user/{person_id}', token)
    return data.get('roles', [])


def main():
    parser = argparse.ArgumentParser(description='Toon EGH leden')
    parser.add_argument('--roles', action='store_true',
                        help='Toon ook toegewezen team/rollen per lid')
    args = parser.parse_args()

    token = load_token()
    people = wt_get(f'/account/{ACCOUNT}/people', token)

    if not people:
        print("Geen leden gevonden.")
        return

    people_sorted = sorted(people, key=lambda p: (p.get('lastName', ''), p.get('firstName', '')))

    role_lookup = {}
    if args.roles:
        role_lookup = build_role_lookup(token)

    print(f"=== EGH Leden ({len(people_sorted)}) ===\n")
    for p in people_sorted:
        name = f"{p.get('firstName', '')} {p.get('lastName', '')}".strip()
        print(name)
        if args.roles:
            role_ids = fetch_person_roles(p['id'], token)
            for team_name, role_name in sorted(
                role_lookup[r] for r in role_ids if r in role_lookup
            ):
                print(f"  {team_name} / {role_name}")


if __name__ == '__main__':
    main()
