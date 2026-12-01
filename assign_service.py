#!/usr/bin/env python3
"""
Assign persons to roles in one or more WorshipTools services.

Usage:
    python assign_service.py <assignments.json>
    python assign_service.py <wt_token> <assignments.json>
    python assign_service.py --dry-run <assignments.json>
    python assign_service.py <wt_token> --dry-run <assignments.json>

Input file format (JSON array):
    [
      {
        "service_id": "<uuid>",
        "assignments": [
          {
            "team": "Worship Team",
            "role": "Gitaar",
            "persons": ["Lid 24", "Lid 45"]
          }
        ]
      }
    ]

Re-POSTing an existing person+role assignment does NOT keep its status: the
REST endpoint overwrites the assignment and clears accepted/declined, putting
the person back on "invitation". This script therefore reads the current
assignments from Firestore first and skips every person+role that is already
assigned, so an accepted/declined status is never wiped. Only genuinely new
person+role combinations are POSTed (they start as "waiting").

With --dry-run every name, team and role is resolved and the full report is
printed, but nothing is written: no POST to the assignment endpoint and no
Firestore PATCH of the service name and notes. It still tries to read the
current assignments so it can show which people would be skipped.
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


def update_service_metadata(service_id, service_name, notes, project, id_token,
                            dry_run=False):
    """Write service_name and/or notes to Firestore via masked PATCH. Skips empty fields.

    With dry_run the mask is computed as usual but nothing is sent; the fields
    that would be written are printed instead.
    """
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

    if dry_run:
        print(f"  Metadata zou worden bijgewerkt: {', '.join(mask_paths)}")
        if service_name:
            print(f"    name  = {service_name!r}")
        if notes:
            print(f"    notes = {notes!r}")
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


def fs_list_assignments(service_id, project, id_token):
    """Returns the current people assignments for a service (Firestore read).

    Each item is {'id', 'user', 'role', 'status'}. Raises on HTTP errors; the
    caller must not POST blind when this read fails, because re-POSTing an
    existing assignment clears its accepted/declined status.
    """
    url = (FS_BASE.format(project=project)
           + f'/accounts/{ACCOUNT}/cuelists/{service_id}/people?pageSize=300')
    req = urllib.request.Request(url, headers={
        'Authorization': f'Bearer {id_token}',
        'Accept': 'application/json',
    })
    with urllib.request.urlopen(req, timeout=15) as r:
        data = json.loads(r.read().decode())

    out = []
    for doc in data.get('documents', []):
        fields = doc.get('fields', {})
        out.append({
            'id': doc.get('name', '').rsplit('/', 1)[-1],
            'user': fields.get('user', {}).get('stringValue', ''),
            'role': fields.get('role', {}).get('stringValue', ''),
            'status': fields.get('status', {}).get('stringValue', ''),
        })
    return out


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


def process_service(token, service_id, assignments, members, roles, existing=None,
                    dry_run=False):
    """Assigns new person+role pairs, skipping pairs that already exist.

    existing is the Firestore assignment list (see fs_list_assignments). When it
    is None the caller could not read the current assignments; in a live run we
    then refuse to POST, because that would clear accepted/declined statuses.
    """
    date = get_service_date(token, service_id)
    print(f"\nService: {service_id} ({date})")

    ok = 0
    errors = 0
    skipped = 0
    existing_pairs = {}
    if existing is not None:
        existing_pairs = {(a['user'], a['role']): a['status'] for a in existing}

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
            key = (person_id, role_id)
            if key in existing_pairs:
                current = existing_pairs[key] or 'waiting'
                print(f"    SKIP {person_name} (al toegewezen, status: {current})")
                skipped += 1
                continue

            if dry_run:
                status, resp = 201, {'id': 'dry-run'}
            else:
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

    return ok, errors, skipped


def main():
    dry_run = '--dry-run' in sys.argv[1:]
    args = [a for a in sys.argv[1:] if a != '--dry-run']

    if len(args) == 1:
        token = load_token()
        input_file = args[0]
    elif len(args) == 2:
        token = args[0]
        input_file = args[1]
    else:
        print("Usage: python assign_service.py [--dry-run] <assignments.json>")
        print("       python assign_service.py <wt_token> [--dry-run] <assignments.json>")
        sys.exit(1)

    if dry_run:
        print("=== DRY RUN (no writes) ===")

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
    # Live runs always need a Firestore read: it is the only way to see which
    # person+role pairs already exist, and re-POSTing them clears their status.
    if not dry_run:
        print("Firebase token ophalen...")
        fb_project, fb_id_token = get_firebase_token(token)
        print("  OK")
    else:
        try:
            fb_project, fb_id_token = get_firebase_token(token)
        except Exception as e:
            print(f"  WAARSCHUWING: kon bestaande toewijzingen niet lezen ({e}); "
                  "skip-detectie is uitgeschakeld in deze dry-run.")

    total_ok = 0
    total_errors = 0
    total_skipped = 0

    for entry in data:
        service_id = entry.get('service_id')
        assignments = entry.get('assignments', [])
        if not service_id:
            print("ERROR: entry missing 'service_id', skipping")
            total_errors += 1
            continue

        if needs_metadata:
            update_service_metadata(
                service_id,
                entry.get('service_name', ''),
                entry.get('notes', ''),
                fb_project,
                fb_id_token,
                dry_run=dry_run,
            )

        existing = None
        if fb_id_token:
            try:
                existing = fs_list_assignments(service_id, fb_project, fb_id_token)
            except Exception as e:
                if not dry_run:
                    print(f"ERROR: kon bestaande toewijzingen niet lezen ({e}); "
                          "service overgeslagen om statussen niet te wissen.")
                    total_errors += 1
                    continue
                print(f"  WAARSCHUWING: bestaande toewijzingen niet leesbaar ({e}).")

        ok, errors, skipped = process_service(token, service_id, assignments, members,
                                              roles, existing=existing, dry_run=dry_run)
        total_ok += ok
        total_errors += errors
        total_skipped += skipped

    if dry_run:
        print(f"\nDry run: {total_ok} would be assigned, {total_skipped} already assigned "
              f"(skipped), {total_errors} errors. Nothing written.")
    else:
        print(f"\nDone: {total_ok} assigned, {total_skipped} already assigned (skipped), "
              f"{total_errors} errors")


if __name__ == '__main__':
    main()
