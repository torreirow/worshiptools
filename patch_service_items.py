#!/usr/bin/env python3
"""
Kopieer items (songs/cues) van een brondienst naar bestaande diensten.

Gebruik:
    python patch_service_items.py <source_id> <target_id> [<target2> ...]
    python patch_service_items.py <source_id> --from-roster [--date-from YYYY-MM-DD]

Opties:
    --from-roster           Lees doeldienst-IDs uit zomerrooster-2026-worship.json
    --date-from YYYY-MM-DD  Alleen diensten op of na deze datum (standaard: eerste aug-entry)
    --dry-run               Toon wat er zou gebeuren, schrijf niets

De naam, datum en bezetting van de doeldiensten blijven ongewijzigd.
"""

import sys
import copy
import json
import urllib.request
import urllib.error

from config import ACCOUNT

BASE = 'https://api.worship.tools/v1'
TOKEN_FILE = 'token.txt'
ROSTER_FILE = 'zomerrooster-2026-worship.json'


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
            print("Token verlopen. Voer eerst 'python get_token.py' uit.")
            sys.exit(1)
        raise


def post_json(url, body):
    req = urllib.request.Request(
        url,
        data=json.dumps(body).encode(),
        headers={'Content-Type': 'application/json', 'Accept': 'application/json'},
        method='POST'
    )
    with urllib.request.urlopen(req, timeout=10) as r:
        return json.loads(r.read().decode())


def get_firebase_token(wt_token):
    fb_config = wt_get('/config/firebase', wt_token)
    fb_custom = wt_get('/firebase/token', wt_token)
    resp = post_json(
        f'https://identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken?key={fb_config["apiKey"]}',
        {'token': fb_custom['token'], 'returnSecureToken': True}
    )
    return fb_config, resp['idToken']


def fs_get(fs_base, path, headers):
    req = urllib.request.Request(f'{fs_base}/{path}', headers=headers)
    with urllib.request.urlopen(req, timeout=10) as r:
        return json.loads(r.read().decode())


def fs_patch(fs_base, path, body, headers):
    req = urllib.request.Request(
        f'{fs_base}/{path}',
        data=json.dumps(body).encode(),
        headers=headers,
        method='PATCH'
    )
    with urllib.request.urlopen(req, timeout=15) as r:
        return json.loads(r.read().decode())


def clear_persons_from_groups(fields):
    """Verwijder personen uit groups zodat de brondienst-bezetting niet meegekopieerd wordt."""
    if 'groups' not in fields:
        return
    for group in fields['groups'].get('arrayValue', {}).get('values', []):
        for role in group.get('mapValue', {}).get('fields', {}).get('roles', {}).get('arrayValue', {}).get('values', []):
            role.get('mapValue', {}).get('fields', {}).pop('persons', None)


def patch_items(wt_token, source_id, target_entries, dry_run=False):
    print("Authenticeren...")
    fb_config, fb_id_token = get_firebase_token(wt_token)
    PROJECT = fb_config['projectId']
    FS_BASE = f'https://firestore.googleapis.com/v1/projects/{PROJECT}/databases/(default)/documents'
    fb_headers = {
        'Authorization': f'Bearer {fb_id_token}',
        'Accept': 'application/json',
        'Content-Type': 'application/json',
    }

    print(f"\nBrondienst lezen: {source_id}")
    source_doc = fs_get(FS_BASE, f'accounts/{ACCOUNT}/cuelists/{source_id}', fb_headers)
    source_fields = source_doc['fields']
    item_keys = [k for k in source_fields if k not in ('name', 'service', 'groups')]
    print(f"  Alle velden  : {sorted(source_fields.keys())}")
    print(f"  Item-velden  : {item_keys}")

    ok = 0
    for entry in target_entries:
        target_id = entry['service_id']
        date = entry.get('date', '?')
        print(f"\n  Doeldienst {date}  {target_id}")

        target_doc = fs_get(FS_BASE, f'accounts/{ACCOUNT}/cuelists/{target_id}', fb_headers)
        target_fields = target_doc['fields']

        # Begin met bronvelden (bevat de items), overschrijf metadata met doelwaarden
        merged = copy.deepcopy(source_fields)

        for key in ('name', 'service', 'groups'):
            if key in target_fields:
                merged[key] = copy.deepcopy(target_fields[key])

        # Zorg dat brondienst-bezetting niet meekomt
        clear_persons_from_groups(merged)

        if dry_run:
            print(f"  DRY RUN: zou item-velden {item_keys} naar {target_id} kopiëren")
        else:
            fs_patch(FS_BASE, f'accounts/{ACCOUNT}/cuelists/{target_id}', {'fields': merged}, fb_headers)
            print(f"  ✓ Klaar")
            ok += 1

    if not dry_run:
        print(f"\n{ok}/{len(target_entries)} dienst(en) bijgewerkt.")
    else:
        print(f"\nDRY RUN klaar — {len(target_entries)} dienst(en) zouden bijgewerkt worden.")


def main():
    args = sys.argv[1:]
    dry_run = '--dry-run' in args
    args = [a for a in args if a != '--dry-run']

    from_roster = '--from-roster' in args
    args = [a for a in args if a != '--from-roster']

    date_from = None
    if '--date-from' in args:
        idx = args.index('--date-from')
        date_from = args[idx + 1]
        args = args[:idx] + args[idx + 2:]

    if not args:
        print(__doc__)
        sys.exit(1)

    source_id = args[0]

    if from_roster:
        with open(ROSTER_FILE) as f:
            roster = json.load(f)
        target_entries = [
            s for s in roster
            if s.get('service_id') and (not date_from or s.get('date', '') >= date_from)
        ]
        if not target_entries:
            msg = f"Geen diensten gevonden in {ROSTER_FILE}"
            if date_from:
                msg += f" vanaf {date_from}"
            print(msg)
            sys.exit(1)
        print(f"Doeldiensten uit roster: {len(target_entries)}")
        for e in target_entries:
            print(f"  {e['date']}  {e['service_id']}")
    elif len(args) > 1:
        target_entries = [{'service_id': sid, 'date': '?'} for sid in args[1:]]
    else:
        print("Geef target service IDs op of gebruik --from-roster")
        sys.exit(1)

    wt_token = load_token()
    patch_items(wt_token, source_id, target_entries, dry_run=dry_run)


if __name__ == '__main__':
    main()
