#!/usr/bin/env python3
"""
Schrijf de orde uit order_template.json naar augustus-diensten.

order_template.json bevat de Firestore 'data' van de 2-augustus dienst
na handmatige aanpassingen — dit is de bron voor alle andere diensten.

Naam, datum, notities en bezetting van doeldiensten blijven ongewijzigd.

Gebruik:
    python apply_example_order.py [--dry-run]
    python apply_example_order.py <id> [<id2> ...] [--dry-run]
    python apply_example_order.py --from-roster [--date-from YYYY-MM-DD] [--dry-run]
"""

import sys
import copy
import json
import urllib.request
import urllib.error

from config import ACCOUNT

BASE          = 'https://api.worship.tools/v1'
TOKEN_FILE    = 'token.txt'
ROSTER_FILE   = 'zomerrooster-2026-worship.json'
TEMPLATE_FILE = 'order_template.json'

DEFAULT_DATE_FROM = '2026-08-09'   # 2-aug is de bron, start bij 9-aug
DEFAULT_TARGET_IDS = [
    '1c765c34-2d0f-4429-b165-80b4ff6a5b37',  # 2026-08-09
    'a56e7f13-b57c-49b7-a796-71de794ac3dd',  # 2026-08-16
    'c31348af-655e-4c07-9192-2fb54b57feaa',  # 2026-08-23
    '46b9bff9-751c-4069-861a-6994750d86bd',  # 2026-08-30
]


# ---------------------------------------------------------------------------
# Firestore helpers
# ---------------------------------------------------------------------------

def load_token():
    try:
        return open(TOKEN_FILE).read().strip()
    except FileNotFoundError:
        print("Geen token. Voer eerst 'python get_token.py' uit.")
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
        f'https://identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken'
        f'?key={fb_config["apiKey"]}',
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
        headers={**headers, 'Content-Type': 'application/json'},
        method='PATCH'
    )
    with urllib.request.urlopen(req, timeout=15) as r:
        return json.loads(r.read().decode())


# ---------------------------------------------------------------------------
# Hoofd-logica
# ---------------------------------------------------------------------------

def apply_order(wt_token, target_entries, dry_run=False):
    # Laad template uit JSON
    try:
        with open(TEMPLATE_FILE) as f:
            template_data = json.load(f)
    except FileNotFoundError:
        print(f"{TEMPLATE_FILE} niet gevonden.")
        sys.exit(1)

    cues = (
        template_data.get('mapValue', {}).get('fields', {})
        .get('cues', {}).get('arrayValue', {}).get('values', [])
    )
    names = [
        c['mapValue']['fields'].get('cue_name', {}).get('stringValue',
        c['mapValue']['fields'].get('displayName', {}).get('stringValue', '?'))
        for c in cues
    ]
    print(f'Template: {TEMPLATE_FILE} ({len(cues)} cues)')
    for n in names:
        print(f'  · {n}')

    print('\nAuthenticeren...')
    fb_config, fb_id_token = get_firebase_token(wt_token)
    PROJECT = fb_config['projectId']
    FS_BASE = (f'https://firestore.googleapis.com/v1/projects/{PROJECT}'
               f'/databases/(default)/documents')
    fb_headers = {
        'Authorization': f'Bearer {fb_id_token}',
        'Accept':        'application/json',
        'Content-Type':  'application/json',
    }

    ok = 0
    for entry in target_entries:
        target_id = entry['service_id']
        date      = entry.get('date', '?')
        print(f'\n  Doeldienst {date}  {target_id}')

        target_doc    = fs_get(FS_BASE, f'accounts/{ACCOUNT}/cuelists/{target_id}', fb_headers)
        target_fields = copy.deepcopy(target_doc['fields'])
        target_fields['data'] = copy.deepcopy(template_data)

        if dry_run:
            print(f'  DRY RUN: {len(cues)} cues')
        else:
            fs_patch(
                FS_BASE,
                f'accounts/{ACCOUNT}/cuelists/{target_id}',
                {'fields': target_fields},
                fb_headers,
            )
            print('  ✓ Klaar')
            ok += 1

    if dry_run:
        print(f'\nDRY RUN — {len(target_entries)} dienst(en) zouden worden bijgewerkt.')
    else:
        print(f'\n{ok}/{len(target_entries)} dienst(en) bijgewerkt.')


def main():
    args        = sys.argv[1:]
    dry_run     = '--dry-run' in args
    args        = [a for a in args if a != '--dry-run']

    from_roster = '--from-roster' in args
    args        = [a for a in args if a != '--from-roster']

    date_from = DEFAULT_DATE_FROM
    if '--date-from' in args:
        idx       = args.index('--date-from')
        date_from = args[idx + 1]
        args      = args[:idx] + args[idx + 2:]

    if from_roster:
        with open(ROSTER_FILE) as f:
            roster = json.load(f)
        target_entries = [
            s for s in roster
            if s.get('service_id') and s.get('date', '') >= date_from
        ]
    elif args:
        target_entries = [{'service_id': sid, 'date': '?'} for sid in args]
    else:
        target_entries = [
            {'service_id': sid, 'date': '?'}
            for sid in DEFAULT_TARGET_IDS
        ]

    if not target_entries:
        print('Geen doeldiensten gevonden.')
        sys.exit(1)

    print(f'Doeldiensten ({len(target_entries)}):')
    for e in target_entries:
        print(f'  {e.get("date","?")}  {e["service_id"]}')

    wt_token = load_token()
    apply_order(wt_token, target_entries, dry_run=dry_run)


if __name__ == '__main__':
    main()
