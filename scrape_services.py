#!/usr/bin/env python3
"""
Toon de upcoming services voor EGH.

Gebruik:
    python scrape_services.py

Leest token automatisch uit token.txt (aangemaakt door get_token.py).
"""

import json
import urllib.request
import urllib.error
from datetime import datetime

from config import ACCOUNT

BASE = 'https://api.worship.tools/v1'
TOKEN_FILE = 'token.txt'

DAYS   = ['ma', 'di', 'wo', 'do', 'vr', 'za', 'zo']
MONTHS = ['jan', 'feb', 'mrt', 'apr', 'mei', 'jun', 'jul', 'aug', 'sep', 'okt', 'nov', 'dec']


def load_token():
    try:
        return open(TOKEN_FILE).read().strip()
    except FileNotFoundError:
        print(f"Geen token gevonden. Voer eerst 'python get_token.py' uit.")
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


def fmt_date(time_str):
    dt = datetime.fromisoformat(time_str)
    return f"{DAYS[dt.weekday()]} {dt.day} {MONTHS[dt.month-1]} {dt.year} {dt.strftime('%H:%M')}"


def main():
    token = load_token()

    type_data = wt_get(f'/account/{ACCOUNT}/meta/service-types', token)
    type_names = {t['id']: t['name'] for t in type_data} if isinstance(type_data, list) else {}

    data = wt_get(f'/account/{ACCOUNT}/service', token)
    services = data['response']['docs']

    print(f"=== EGH Upcoming Services ({len(services)}) ===\n")
    for s in services:
        times = s.get('times', [])
        date_str = fmt_date(times[0]) if times else '?'
        type_name = type_names.get(s.get('type', ''), '')
        roles = s.get('roleStatus', {})

        print(f"📅 {date_str}")
        print(f"   {s.get('name', '(geen naam)')}" + (f"  [{type_name}]" if type_name else ""))
        print(f"   {s['id']}")
        print(f"   Songs: {len(s.get('songs', []))}  ✅ {roles.get('accepted',0)}  ⏳ {roles.get('waiting',0)}  ❌ {roles.get('declined',0)}")
        print()


if __name__ == '__main__':
    main()
