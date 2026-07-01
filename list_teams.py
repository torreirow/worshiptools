#!/usr/bin/env python3
"""
Toon alle vaste Teams van de EGH organisatie met naam, ID en rollen.

Gebruik:
    python list_teams.py

Leest token automatisch uit token.txt (aangemaakt door get_token.py).
"""

import json
import urllib.request
import urllib.error

from config import ACCOUNT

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
    teams = wt_get(f'/account/{ACCOUNT}/meta/roles', token)

    active_teams = [t for t in teams if not t.get('archived', False)]

    if not active_teams:
        print("Geen teams gevonden.")
        return

    print(f"=== EGH Teams ({len(active_teams)}) ===\n")
    for team in active_teams:
        print(f"{team['name']}")
        print(f"  ID: {team['id']}")
        active_roles = [r for r in team.get('roles', []) if not r.get('archived', False)]
        if active_roles:
            for role in active_roles:
                print(f"  - {role['name']}  ({role['id']})")
        print()


if __name__ == '__main__':
    main()
