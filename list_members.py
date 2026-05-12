#!/usr/bin/env python3
"""
Toon alle leden van de EGH organisatie met naam en user-ID.

Gebruik:
    python list_members.py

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
    people = wt_get(f'/account/{ACCOUNT}/people', token)

    if not people:
        print("Geen leden gevonden.")
        return

    people_sorted = sorted(people, key=lambda p: (p.get('lastName', ''), p.get('firstName', '')))

    print(f"=== EGH Leden ({len(people_sorted)}) ===\n")
    for p in people_sorted:
        name = f"{p.get('firstName', '')} {p.get('lastName', '')}".strip()
        print(f"{p['id']}  {name}")


if __name__ == '__main__':
    main()
