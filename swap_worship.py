#!/usr/bin/env python3
"""
Swap the Worship Team of two services.

Usage:
    python swap_worship.py <YYYY-MM-DD> <YYYY-MM-DD>
    python swap_worship.py --dry-run <YYYY-MM-DD> <YYYY-MM-DD>

Every Worship Team assignment moves to the other service, and the team number
at the start of the service name and notes ("Team <nr>") is swapped. Speaker,
other teams and the order of service stay where they are.

- A person+role present on both services stays untouched (keeps its status).
- Declined assignments are removed and not carried over.
- Moved assignments are new assignments: their status (accepted/waiting) is
  reset and the person has to respond again.

New assignments are written first and old ones deleted afterwards, so a
failure halfway never leaves a service with fewer people than before.
Running the script twice on the same dates swaps everything back.
"""

import sys
import json
import re
import urllib.request
import urllib.error

from config import ACCOUNT
from assign_service import (BASE, FS_BASE, load_token, wt_get, wt_post,
                            get_firebase_token, update_service_metadata)

TEAM = 'Worship Team'


def find_service(token, date):
    data = wt_get(f'/account/{ACCOUNT}/service?past=hidden&sort=times_ss+asc&rows=200&start=0', token)
    matches = [s for s in data['response']['docs'] if (s.get('times') or [''])[0].startswith(date)]
    if len(matches) != 1:
        print(f"ERROR: expected 1 service on {date}, found {len(matches)}")
        sys.exit(1)
    return matches[0]['id']


def fs_get(url, id_token):
    req = urllib.request.Request(url, headers={'Authorization': f'Bearer {id_token}'})
    with urllib.request.urlopen(req, timeout=10) as r:
        return json.loads(r.read().decode())


def load_service(service_id, roles, project, id_token):
    """Returns (name, notes, {(user, role): (assignment_id, status)}) for the Worship Team."""
    base = FS_BASE.format(project=project) + f'/accounts/{ACCOUNT}/cuelists/{service_id}'
    fields = fs_get(base, id_token)['fields']
    name = fields['name']['stringValue']
    notes = (fields.get('service', {}).get('mapValue', {}).get('fields', {})
             .get('notes', {}).get('stringValue', ''))
    assignments = {}
    for doc in fs_get(base + '/people?pageSize=300', id_token).get('documents', []):
        f = doc['fields']
        if f['role']['stringValue'] in roles:
            key = (f['user']['stringValue'], f['role']['stringValue'])
            assignments[key] = (doc['name'].rsplit('/', 1)[1], f.get('status', {}).get('stringValue', ''))
    return name, notes, assignments


def team_number(text):
    m = re.match(r'Team (\d+)\b', text)
    return m.group(1) if m else None


def set_team_number(text, nr):
    return re.sub(r'^Team \d+\b', f'Team {nr}', text)


def wt_delete(path, token):
    req = urllib.request.Request(BASE + path, headers={'Authorization': f'Bearer {token}'},
                                 method='DELETE')
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status
    except urllib.error.HTTPError as e:
        return e.code


def main():
    dry_run = '--dry-run' in sys.argv[1:]
    dates = [a for a in sys.argv[1:] if a != '--dry-run']
    if len(dates) != 2 or dates[0] == dates[1]:
        print(__doc__)
        sys.exit(1)

    if dry_run:
        print("=== DRY RUN (no writes) ===")

    token = load_token()
    roles = {r['id']: r['name'] for t in wt_get(f'/account/{ACCOUNT}/meta/roles', token)
             if t['name'] == TEAM for r in t.get('roles', [])}
    people = {p['id']: f"{p['firstName']} {p['lastName']}".strip()
              for p in wt_get(f'/account/{ACCOUNT}/people', token)}
    project, id_token = get_firebase_token(token)

    a, b = (find_service(token, d) for d in dates)
    svc = {s: load_service(s, roles, project, id_token) for s in (a, b)}
    other = {a: b, b: a}

    def label(key):
        return f"{roles[key[1]]:20} {people.get(key[0], key[0])}"

    adds, deletes = [], []
    for src in (a, b):
        dst_assignments = svc[other[src]][2]
        for key, (assignment_id, status) in svc[src][2].items():
            if key in dst_assignments:
                continue
            deletes.append((src, key, assignment_id))
            if status != 'declined':
                adds.append((other[src], key))

    metadata = {}
    for s, date in zip((a, b), dates):
        name, notes, _ = svc[s]
        nr = team_number(svc[other[s]][0])
        new_name = set_team_number(name, nr) if nr else name
        new_notes = set_team_number(notes, nr) if nr else notes
        metadata[s] = (new_name, new_notes)
        print(f"\n{date}  {s}")
        print(f"  name : {name!r} -> {new_name!r}")
        print(f"  notes: {notes!r} -> {new_notes!r}")
        for sid, key in adds:
            if sid == s:
                print(f"  + {label(key)}")
        for sid, key, _ in deletes:
            if sid == s:
                print(f"  - {label(key)}")

    if dry_run:
        print(f"\nDry run: {len(adds)} would be assigned, {len(deletes)} removed. Nothing written.")
        return

    print()
    errors = 0
    for sid, key in adds:
        status, resp = wt_post(f'/account/{ACCOUNT}/service/{sid}/people', token,
                               {'user': key[0], 'role': key[1]})
        ok = status == 201
        errors += not ok
        print(f"  {'OK   +' if ok else f'ERROR + (HTTP {status})'} {sid[:8]} {label(key)}")
    if errors:
        print(f"\n{errors} assignments failed; nothing deleted and names unchanged.")
        sys.exit(1)

    for sid, key, assignment_id in deletes:
        status = wt_delete(f'/account/{ACCOUNT}/service/{sid}/people/{assignment_id}', token)
        ok = status in (200, 204)
        errors += not ok
        print(f"  {'OK   -' if ok else f'ERROR - (HTTP {status})'} {sid[:8]} {label(key)}")

    for s, (new_name, new_notes) in metadata.items():
        if (new_name, new_notes) != svc[s][:2]:
            update_service_metadata(s, new_name, new_notes, project, id_token)

    print(f"\nDone: {len(adds)} assigned, {len(deletes)} removed, {errors} errors.")


if __name__ == '__main__':
    main()
