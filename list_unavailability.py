#!/usr/bin/env python3
"""
Toon wie wanneer niet beschikbaar is in WorshipTools.

Gebruik:
    python list_unavailability.py --profiles           # per persoon
    python list_unavailability.py --services           # per komende dienst (standaard 10)
    python list_unavailability.py --services --all     # alle komende diensten

Leest token automatisch uit token.txt (aangemaakt door get_token.py).
"""

import argparse
import json
import urllib.request
import urllib.error
from datetime import date, datetime

from config import ACCOUNT

BASE = 'https://api.worship.tools/v1'
TOKEN_FILE = 'token.txt'

DAYS   = ['ma', 'di', 'wo', 'do', 'vr', 'za', 'zo']
MONTHS = ['jan', 'feb', 'mrt', 'apr', 'mei', 'jun', 'jul', 'aug', 'sep', 'okt', 'nov', 'dec']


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


def fetch_services(token, fetch_all=False):
    params = 'past=hidden&sort=times_ss+asc'
    if fetch_all:
        params += '&rows=100'
    data = wt_get(f'/account/{ACCOUNT}/service?{params}', token)
    services = []
    for s in data['response']['docs']:
        times = s.get('times', [])
        if not times:
            continue
        dt = datetime.fromisoformat(times[0])
        services.append({
            'id': s['id'],
            'name': s.get('name', '(geen naam)'),
            'date': dt.date().isoformat(),
            'label': f"{DAYS[dt.weekday()]} {dt.day} {MONTHS[dt.month-1]} {dt.year}",
        })
    return services


def date_in_range(check_date, start, end):
    return start <= check_date <= end


def fmt_period(blockout):
    start = blockout.get('start', '')
    end   = blockout.get('end', '')
    reason = blockout.get('reason', '')
    period = start if start == end else f"{start} – {end}"
    return f"{period}  {reason}".rstrip()


def show_profiles(people):
    today = date.today().isoformat()
    sorted_people = sorted(people.values(), key=lambda p: p['name'].split()[-1])

    print("=== Afwezigheid per profiel ===\n")
    found = False
    for p in sorted_people:
        future = [b for b in p['blockoutDates'] if b.get('end', '') >= today]
        if not future:
            continue
        found = True
        print(p['name'])
        for b in sorted(future, key=lambda x: x.get('start', '')):
            print(f"  {fmt_period(b)}")
        print()

    if not found:
        print("Niemand heeft toekomstige afwezigheid opgegeven.")


def show_services(services, people):
    print(f"=== Afwezigheid per dienst ({len(services)} diensten) ===\n")
    for svc in services:
        svc_date = svc['date']
        absent = []
        for p in people.values():
            for b in p['blockoutDates']:
                start = b.get('start', '')
                end   = b.get('end', '')
                if start and end and date_in_range(svc_date, start, end):
                    absent.append(f"  {p['name']}  ({fmt_period(b)})")
                    break

        print(f"{svc['label']} — {svc['name']}")
        if absent:
            for line in sorted(absent):
                print(line)
        else:
            print("  <none>")
        print()


def main():
    parser = argparse.ArgumentParser(description='Toon afwezigheid in WorshipTools.')
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument('--profiles', action='store_true', help='Toon per persoon')
    mode.add_argument('--services', action='store_true', help='Toon per komende dienst')
    parser.add_argument('--all', dest='fetch_all', action='store_true',
                        help='Haal alle komende diensten op (standaard: 10)')
    args = parser.parse_args()

    token = load_token()
    people = fetch_people(token)

    if args.profiles:
        show_profiles(people)
    else:
        services = fetch_services(token, fetch_all=args.fetch_all)
        show_services(services, people)


if __name__ == '__main__':
    main()
