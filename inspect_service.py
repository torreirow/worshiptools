#!/usr/bin/env python3
"""
Toon de ruwe Firestore-structuur van een dienst.

Gebruik:
    python inspect_service.py <service_id>
"""

import sys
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


def main():
    if len(sys.argv) < 2:
        print(__doc__)
        sys.exit(1)

    service_id = sys.argv[1]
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

    print(f"\nCuelist document: {service_id}")
    req = urllib.request.Request(
        f'{FS_BASE}/accounts/{ACCOUNT}/cuelists/{service_id}',
        headers=fb_headers
    )
    with urllib.request.urlopen(req, timeout=10) as r:
        doc = json.loads(r.read().decode())

    fields = doc.get('fields', {})
    print(f"Top-level velden: {sorted(fields.keys())}\n")
    print("=== VOLLEDIGE STRUCTUUR ===")
    print(json.dumps(doc, indent=2, ensure_ascii=False))


if __name__ == '__main__':
    main()
