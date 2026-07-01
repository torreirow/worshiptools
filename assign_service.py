#!/usr/bin/env python3
"""
Assign persons to roles in one or more WorshipTools services.

Usage:
    python assign_service.py <assignments.json>
    python assign_service.py <wt_token> <assignments.json>

Input file format (JSON array):
    [
      {
        "service_id": "<uuid>",
        "assignments": [
          {
            "team": "Worship Team",
            "role": "Gitaar",
            "persons": ["Jan de Boer", "Piet Janssen"]
          }
        ]
      }
    ]

The assignment endpoint is idempotent: assigning the same person+role to the
same service is safe to repeat and will not create duplicates.
"""

import sys
import json
import urllib.request
import urllib.error

from config import ACCOUNT

BASE = 'https://api.worship.tools/v1'
FS_BASE = 'https://firestore.googleapis.com/v1/projects/{project}/databases/(default)/documents'


def load_token():
    try:
        return open('token.txt').read().strip()
    except FileNotFoundError:
        print("No token found. Run 'python get_token.py' first.")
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
            print("Token expired. Run 'python get_token.py' to refresh.")
            sys.exit(1)
        raise


def wt_post(path, token, body):
    req = urllib.request.Request(
        BASE + path,
        data=json.dumps(body).encode(),
        headers={
            'Authorization': f'Bearer {token}',
            'Accept': 'application/json',
            'Content-Type': 'application/json',
        },
        method='POST'
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, json.loads(r.read().decode())
    except urllib.error.HTTPError as e:
        if e.code == 401:
            print("Token expired. Run 'python get_token.py' to refresh.")
            sys.exit(1)
        return e.code, e.read().decode()


def get_firebase_token(wt_token):
    """Returns (project_id, firebase_id_token) using the two-step auth flow."""
    fb_config = wt_get('/config/firebase', wt_token)
    fb_custom = wt_get('/firebase/token', wt_token)
    req = urllib.request.Request(
        f'https://identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken?key={fb_config["apiKey"]}',
        data=json.dumps({'token': fb_custom['token'], 'returnSecureToken': True}).encode(),
        headers={'Content-Type': 'application/json', 'Accept': 'application/json'},
        method='POST'
    )
    with urllib.request.urlopen(req, timeout=10) as r:
        id_token = json.loads(r.read().decode())['idToken']
    return fb_config['projectId'], id_token


def update_service_metadata(service_id, service_name, notes, project, id_token):
    """Write service_name and/or notes to Firestore via masked PATCH. Skips empty fields."""
    fields = {}
    mask_paths = []

    if service_name:
        fields['name'] = {'stringValue': service_name}
        mask_paths.append('name')

    if notes:
        fields['service'] = {'mapValue': {'fields': {'notes': {'stringValue': notes}}}}
        mask_paths.append('service.notes')

    if not mask_paths:
        return

    url = (
        FS_BASE.format(project=project)
        + f'/accounts/{ACCOUNT}/cuelists/{service_id}'
        + '?' + '&'.join(f'updateMask.fieldPaths={p}' for p in mask_paths)
    )
    req = urllib.request.Request(
        url,
        data=json.dumps({'fields': fields}).encode(),
        headers={
            'Authorization': f'Bearer {id_token}',
            'Content-Type': 'application/json',
            'Accept': 'application/json',
        },
        method='PATCH'
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            r.read()
        updated = ', '.join(mask_paths)
        print(f"  Metadata bijgewerkt: {updated}")
    except urllib.error.HTTPError as e:
        print(f"  WAARSCHUWING: metadata update mislukt (HTTP {e.code}): {e.read().decode()[:100]}")


def build_member_lookup(token):
    """Returns dict: 'First Last' -> person_id. Raises on duplicate names."""
    people = wt_get(f'/account/{ACCOUNT}/people', token)
    lookup = {}
    duplicates = []
    for p in people:
        full_name = f"{p['firstName']} {p['lastName']}"
        if full_name in lookup:
            duplicates.append(full_name)
        else:
            lookup[full_name] = p['id']
    if duplicates:
        print("ERROR: duplicate names found in member list:")
        for name in duplicates:
            print(f"  '{name}' — use person ID directly in JSON to disambiguate")
        sys.exit(1)
    return lookup


def build_role_lookup(token):
    """Returns dict: 'Team Name' -> { 'Role Name': role_id }"""
    teams = wt_get(f'/account/{ACCOUNT}/meta/roles', token)
    lookup = {}
    for team in teams:
        if team.get('archived'):
            continue
        team_name = team['name']
        lookup[team_name] = {}
        for role in team.get('roles', []):
            if not role.get('archived'):
                lookup[team_name][role['name']] = role['id']
    return lookup


def get_service_date(token, service_id):
    """Returns a date string for display, or the service_id if unavailable."""
    try:
        detail = wt_get(f'/account/{ACCOUNT}/service/{service_id}', token)
        times = detail.get('service', {}).get('times', [])
        if times:
            return times[0]['time'][:10]
    except Exception:
        pass
    return service_id


def process_service(token, service_id, assignments, members, roles):
    date = get_service_date(token, service_id)
    print(f"\nService: {service_id} ({date})")

    ok = 0
    errors = 0

    for assignment in assignments:
        team_name = assignment.get('team', '')
        role_name = assignment.get('role', '')
        persons = assignment.get('persons', [])

        print(f"  {team_name} / {role_name}")

        if team_name not in roles:
            print(f"    ERROR team '{team_name}' not found")
            errors += 1
            continue

        if role_name not in roles[team_name]:
            print(f"    ERROR role '{role_name}' not found in team '{team_name}'")
            errors += 1
            continue

        role_id = roles[team_name][role_name]

        for person_name in persons:
            if person_name not in members:
                print(f"    ERROR '{person_name}' not found in member list")
                errors += 1
                continue

            person_id = members[person_name]
            status, resp = wt_post(
                f'/account/{ACCOUNT}/service/{service_id}/people',
                token,
                {'user': person_id, 'role': role_id}
            )

            if status == 201:
                print(f"    OK   {person_name}")
                ok += 1
            else:
                print(f"    ERROR {person_name} (HTTP {status}: {resp})")
                errors += 1

    return ok, errors


def main():
    if len(sys.argv) == 2:
        token = load_token()
        input_file = sys.argv[1]
    elif len(sys.argv) == 3:
        token = sys.argv[1]
        input_file = sys.argv[2]
    else:
        print("Usage: python assign_service.py <assignments.json>")
        print("       python assign_service.py <wt_token> <assignments.json>")
        sys.exit(1)

    try:
        with open(input_file) as f:
            data = json.load(f)
    except FileNotFoundError:
        print(f"Input file not found: {input_file}")
        sys.exit(1)
    except json.JSONDecodeError as e:
        print(f"Invalid JSON in {input_file}: {e}")
        sys.exit(1)

    if not isinstance(data, list):
        print("Input file must be a JSON array.")
        sys.exit(1)

    print("Loading members...")
    members = build_member_lookup(token)
    print(f"  {len(members)} members loaded")

    print("Loading teams and roles...")
    roles = build_role_lookup(token)
    print(f"  {len(roles)} teams loaded")

    needs_metadata = any(entry.get('service_name') or entry.get('notes') for entry in data)
    fb_project = fb_id_token = None
    if needs_metadata:
        print("Firebase token ophalen voor metadata update...")
        fb_project, fb_id_token = get_firebase_token(token)
        print("  OK")

    total_ok = 0
    total_errors = 0

    for entry in data:
        service_id = entry.get('service_id')
        assignments = entry.get('assignments', [])
        if not service_id:
            print("ERROR: entry missing 'service_id', skipping")
            total_errors += 1
            continue
        if fb_id_token:
            update_service_metadata(
                service_id,
                entry.get('service_name', ''),
                entry.get('notes', ''),
                fb_project,
                fb_id_token,
            )
        ok, errors = process_service(token, service_id, assignments, members, roles)
        total_ok += ok
        total_errors += errors

    print(f"\nDone: {total_ok} assigned, {total_errors} errors")


if __name__ == '__main__':
    main()
