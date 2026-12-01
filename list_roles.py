#!/usr/bin/env python3
"""
Toon alle teams en rollen met de toegewezen leden per rol.

Gebruik:
    python list_roles.py

Leest token automatisch uit token.txt (aangemaakt door get_token.py).
"""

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


def main():
    token = load_token()

    people = wt_get(f'/account/{ACCOUNT}/people', token)
    person_names = {
        p['id']: f"{p.get('firstName', '')} {p.get('lastName', '')}".strip()
        for p in people
    }

    teams = wt_get(f'/account/{ACCOUNT}/meta/roles', token)
    active_teams = [t for t in teams if not t.get('archived')]

    role_members = {}
    for team in active_teams:
        for role in team.get('roles', []):
            if not role.get('archived'):
                role_members[role['id']] = []

    for person_id, name in sorted(person_names.items(), key=lambda x: x[1]):
        data = wt_get(f'/org/{ORG}/account/{ACCOUNT}/user/{person_id}', token)
        for role_id in data.get('roles', []):
            if role_id in role_members:
                role_members[role_id].append(name)

    print(f"=== EGH Teams & Rollen ===\n")
    for team in active_teams:
        active_roles = [r for r in team.get('roles', []) if not r.get('archived')]
        if not active_roles:
            continue
        print(team['name'])
        for role in active_roles:
            print(f"  {role['name']}")
            for name in sorted(role_members.get(role['id'], [])):
                print(f"    {name}")
        print()


if __name__ == '__main__':
    main()
