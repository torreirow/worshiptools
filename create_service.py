#!/usr/bin/env python3
"""
Maak lege WorshipTools-diensten aan voor opgegeven datums.

Gebruik:
    python create_service.py <YYYY-MM-DD> [<YYYY-MM-DD> ...]

Voorbeeld:
    python create_service.py 2026-08-02 2026-08-09

Gebaseerd op template-dienst 2026-07-26 (c1617796-...).
De nieuwe dienst:
- Behoudt service-type en structuur van de template
- Naam  : Team <nr> - <Spreker>
- Notes : Team <nr>\n<bijzonderheden hier>
- Tijd  : 10:00 op de opgegeven datum
- Geen songs, geen toegewezen mensen
"""

import sys
import uuid
import copy
import json
import urllib.request
import urllib.error
from datetime import datetime

from config import ACCOUNT

BASE          = 'https://api.worship.tools/v1'
TEMPLATE_ID   = 'c1617796-0ff6-4ff0-b1f4-af2b6b9ee150'  # 2026-07-26

TEMPLATE_NAME  = 'Team <nr> - <Spreker>'
TEMPLATE_NOTES = 'Team <nr>\n<bijzonderheden hier>'
SERVICE_TIME   = '10:00'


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
    fb_custom  = wt_get('/firebase/token', wt_token)
    resp = post_json(
        f'https://identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken?key={fb_config["apiKey"]}',
        {'token': fb_custom['token'], 'returnSecureToken': True}
    )
    return fb_config, resp['idToken']


def load_token():
    try:
        return open('token.txt').read().strip()
    except FileNotFoundError:
        print("Geen token gevonden. Voer eerst 'python get_token.py' uit.")
        sys.exit(1)


def main():
    if len(sys.argv) < 2:
        print("Gebruik: python create_service.py <YYYY-MM-DD> [<YYYY-MM-DD> ...]")
        sys.exit(1)

    dates = sys.argv[1:]
    wt_token = load_token()

    print("Authenticeren...")
    fb_config, fb_id_token = get_firebase_token(wt_token)
    PROJECT = fb_config['projectId']
    FS_BASE = f'https://firestore.googleapis.com/v1/projects/{PROJECT}/databases/(default)/documents'
    fb_headers = {
        'Authorization': f'Bearer {fb_id_token}',
        'Accept': 'application/json',
        'Content-Type': 'application/json',
    }

    print(f"Template laden ({TEMPLATE_ID})...")
    req = urllib.request.Request(
        f'{FS_BASE}/accounts/{ACCOUNT}/cuelists/{TEMPLATE_ID}',
        headers=fb_headers
    )
    with urllib.request.urlopen(req, timeout=10) as r:
        template_doc = json.loads(r.read().decode())

    for date_str in dates:
        try:
            new_date = datetime.fromisoformat(date_str).date()
        except ValueError:
            print(f"Ongeldig datumformaat: {date_str} (verwacht YYYY-MM-DD)")
            continue

        new_doc = copy.deepcopy(template_doc)

        # Naam en notes
        new_doc['fields']['name']['stringValue'] = TEMPLATE_NAME
        new_doc['fields']['service']['mapValue']['fields']['notes']['stringValue'] = TEMPLATE_NOTES

        # Datum instellen op 10:00
        for t in new_doc['fields']['service']['mapValue']['fields']['times']['arrayValue']['values']:
            t['mapValue']['fields']['time']['stringValue'] = f'{date_str}T{SERVICE_TIME}'

        # Songs wissen (data kan arrayValue of mapValue zijn)
        if 'data' in new_doc['fields']:
            data_field = new_doc['fields']['data']
            if 'arrayValue' in data_field:
                data_field['arrayValue']['values'] = []
            elif 'mapValue' in data_field:
                new_doc['fields']['data'] = {'mapValue': {'fields': {}}}

        # Toegewezen mensen wissen
        if 'groups' in new_doc['fields']:
            for group in new_doc['fields']['groups']['arrayValue']['values']:
                for role in group['mapValue']['fields'].get('roles', {}).get('arrayValue', {}).get('values', []):
                    role['mapValue']['fields'].pop('persons', None)

        # Firestore metadata verwijderen
        for key in ('name', 'createTime', 'updateTime'):
            new_doc.pop(key, None)

        new_id = str(uuid.uuid4())
        req = urllib.request.Request(
            f'{FS_BASE}/accounts/{ACCOUNT}/cuelists/{new_id}',
            data=json.dumps({'fields': new_doc['fields']}).encode(),
            headers=fb_headers,
            method='PATCH'
        )
        with urllib.request.urlopen(req, timeout=15) as r:
            json.loads(r.read().decode())

        print(f"\nAangemaakt: {date_str}")
        print(f"  ID  : {new_id}")
        print(f"  URL : https://planning.worshiptools.com/app/account/{ACCOUNT}/service/{new_id}")


if __name__ == '__main__':
    main()
