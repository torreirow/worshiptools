#!/usr/bin/env python3
"""
Copy a WorshipTools service to a new date.

Usage:
    python copy_service.py <source_service_id> <new_date>

Example:
    python copy_service.py 7ce06886-72e1-460a-ae1c-714ec76c76a2 2026-07-05

The copy will:
- Keep all service items (songs, cues)
- Set date to new_date at the same time as the source
- Set Service Name to: Team <nr> - <Spreker>
- Set Notes to:        Team <nr>
                       <bijzonderheden hier>
- Clear all assigned people/roles
"""

import sys
import uuid
import copy
import json
import urllib.request
import urllib.error
from datetime import datetime, timedelta

from config import ACCOUNT

BASE = 'https://api.worship.tools/v1'

TEMPLATE_NAME  = 'Team <nr> - <Spreker>'
TEMPLATE_NOTES = 'Team <nr>\n<bijzonderheden hier>'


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


def copy_service(wt_token, source_id, new_date_str):
    print(f"Authenticating...")
    fb_config, fb_id_token = get_firebase_token(wt_token)
    PROJECT = fb_config['projectId']
    FS_BASE = f'https://firestore.googleapis.com/v1/projects/{PROJECT}/databases/(default)/documents'
    fb_headers = {
        'Authorization': f'Bearer {fb_id_token}',
        'Accept': 'application/json',
        'Content-Type': 'application/json',
    }

    print(f"Reading source service {source_id}...")
    req = urllib.request.Request(f'{FS_BASE}/accounts/{ACCOUNT}/cuelists/{source_id}', headers=fb_headers)
    with urllib.request.urlopen(req, timeout=10) as r:
        source_doc = json.loads(r.read().decode())

    new_doc = copy.deepcopy(source_doc)

    # Template name and notes
    new_doc['fields']['name']['stringValue'] = TEMPLATE_NAME
    new_doc['fields']['service']['mapValue']['fields']['notes']['stringValue'] = TEMPLATE_NOTES

    # Shift times to new date, keep same time-of-day
    new_date = datetime.fromisoformat(new_date_str).date()
    for t in new_doc['fields']['service']['mapValue']['fields']['times']['arrayValue']['values']:
        old_time_str = t['mapValue']['fields']['time']['stringValue']
        old_dt = datetime.fromisoformat(old_time_str)
        new_dt = datetime.combine(new_date, old_dt.time())
        t['mapValue']['fields']['time']['stringValue'] = new_dt.strftime('%Y-%m-%dT%H:%M')

    # Clear assigned people from all roles
    if 'groups' in new_doc['fields']:
        for group in new_doc['fields']['groups']['arrayValue']['values']:
            for role in group['mapValue']['fields'].get('roles', {}).get('arrayValue', {}).get('values', []):
                role['mapValue']['fields'].pop('persons', None)

    # Remove Firestore metadata
    for key in ('name', 'createTime', 'updateTime'):
        new_doc.pop(key, None)

    new_id = str(uuid.uuid4())
    print(f"Writing new service {new_id} for {new_date_str}...")
    req = urllib.request.Request(
        f'{FS_BASE}/accounts/{ACCOUNT}/cuelists/{new_id}',
        data=json.dumps({'fields': new_doc['fields']}).encode(),
        headers=fb_headers,
        method='PATCH'
    )
    with urllib.request.urlopen(req, timeout=15) as r:
        json.loads(r.read().decode())

    print(f"\nDone!")
    print(f"  Service ID : {new_id}")
    print(f"  Date       : {new_date_str}")
    print(f"  Name       : {TEMPLATE_NAME}")
    print(f"  Notes      : {TEMPLATE_NOTES!r}")
    print(f"  URL        : https://planning.worshiptools.com/app/account/{ACCOUNT}/service/{new_id}")
    return new_id


def load_token():
    try:
        return open('token.txt').read().strip()
    except FileNotFoundError:
        print("Geen token gevonden. Voer eerst 'python get_token.py' uit.")
        sys.exit(1)


if __name__ == '__main__':
    if len(sys.argv) == 3:
        wt_token = load_token()
        source_id, new_date = sys.argv[1], sys.argv[2]
    elif len(sys.argv) == 4:
        wt_token, source_id, new_date = sys.argv[1], sys.argv[2], sys.argv[3]
    else:
        print("Usage: python copy_service.py <source_service_id> <new_date YYYY-MM-DD>")
        print("       python copy_service.py <wt_token> <source_service_id> <new_date YYYY-MM-DD>")
        sys.exit(1)

    copy_service(wt_token, source_id, new_date)
