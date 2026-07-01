## 1. Firebase auth helper

- [x] 1.1 Extraheer `get_firebase_token()` naar een herbruikbare functie in `list_members.py` (patroon overnemen uit `assign_service.py`)

## 2. Rol-lookup

- [x] 2.1 Voeg `build_role_lookup(token)` toe: haalt `GET /meta/roles` op en retourneert `{role_id: (team_name, role_name)}` voor alle (ook gearchiveerde) rollen

## 3. Dienst- en bezettingsaggregatie

- [x] 3.1 Voeg `fetch_recent_services(token, n)` toe: haalt de N meest recente diensten op via `GET /account/{accountId}/service` (zonder `past=hidden`, met `rows=N`)
- [x] 3.2 Voeg `fetch_service_people(service_id, id_token, project)` toe: leest Firestore `accounts/{accountId}/cuelists/{serviceId}/people` en retourneert lijst van `(person_id, role_id)` tuples
- [x] 3.3 Voeg `build_person_roles(services, id_token, project, role_lookup)` toe: itereert over diensten, aggregeert per `person_id` een set van `(team_name, role_name)` tuples

## 4. CLI en output

- [x] 4.1 Voeg `--roles` vlag toe aan `main()` via `argparse`
- [x] 4.2 Voeg `--services N` vlag toe (default 20), alleen relevant in combinatie met `--roles`
- [x] 4.3 Pas output aan: toon naam zonder UUID; bij `--roles` print ingeslagen rollen eronder; leden zonder rollen tonen alleen naam
- [x] 4.4 Verifieer dat uitvoer zonder `--roles` identiek blijft aan het huidige gedrag (geen UUID meer wel — dit is een wijziging in de basisoutput)
