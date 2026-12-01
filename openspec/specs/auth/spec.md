# Spec: Authenticatie

## Purpose
De gebruiker kan inloggen op WorshipTools zodat scripts namens hem de API en Firestore kunnen aanspreken.

## Gedrag

### Happy path
1. Gebruiker voert `nix develop --command python get_token.py` uit
2. Chromium opent op `https://auth.worshiptools.com/login`
3. Gebruiker logt handmatig in
4. Script pollt elke seconde op de `weAuthToken` cookie (max 3 minuten)
5. Token wordt opgeslagen in `token.txt`
6. Script toont alle beschikbare organizations (id + naam) via `GET /v1/account`
7. Browser sluit automatisch

### Foutgevallen
- Geen token na 3 minuten → foutmelding + exit(1)
- `token.txt` ontbreekt bij andere scripts → foutmelding met instructie om `get_token.py` te draaien

## Requirements

### Requirement: Interactieve browser-login levert een token op
`get_token.py` SHALL een browser openen op de WorshipTools-loginpagina, wachten tot de gebruiker
handmatig is ingelogd, en de `weAuthToken` cookie opslaan in `token.txt`.

#### Scenario: Succesvolle login
- **WHEN** de gebruiker binnen de wachttijd inlogt
- **THEN** wordt de `weAuthToken` cookie opgeslagen in `token.txt` en sluit de browser automatisch

#### Scenario: Organisaties tonen na login
- **WHEN** het token is opgeslagen
- **THEN** toont het script de beschikbare organisaties met id en naam via `GET /v1/account`

#### Scenario: Geen token binnen de wachttijd
- **WHEN** er na 3 minuten pollen geen `weAuthToken` cookie is
- **THEN** toont het script een foutmelding en sluit af met exit code 1

---

### Requirement: Andere scripts hergebruiken het opgeslagen token
Elk script dat de API aanspreekt SHALL het token uit `token.txt` lezen en meesturen als
`Authorization: Bearer <token>`, en SHALL een ontbrekend of verlopen token melden met de
instructie om `get_token.py` te draaien.

#### Scenario: Token ontbreekt
- **WHEN** `token.txt` niet bestaat
- **THEN** toont het script een foutmelding met de instructie om `get_token.py` te draaien en sluit af met exit code 1

#### Scenario: Token verlopen
- **WHEN** de API `401 Unauthorized` teruggeeft omdat het token ouder is dan ongeveer een uur
- **THEN** meldt het script dat het token verlopen is met dezelfde instructie, in plaats van de fout door te laten lopen

---

### Requirement: Firestore-writes gebruiken een Firebase ID token
Schrijven naar Firestore SHALL een tweede auth-laag gebruiken: het `weAuthToken` wordt
ingewisseld voor een Firebase custom token en vervolgens voor een Firebase ID token, dat als
Bearer token dient bij Firestore REST calls.

#### Scenario: Tweelaags auth voor een Firestore write
- **WHEN** een script naar Firestore moet schrijven
- **THEN** haalt het achtereenvolgens de Firebase config, een custom token en een ID token op, en gebruikt dat ID token als `Authorization: Bearer`

#### Scenario: Geen refresh
- **WHEN** een token verloopt tijdens gebruik
- **THEN** is er geen automatisch refresh-mechanisme in deze spec en moet `get_token.py` opnieuw worden uitgevoerd

---

## Token lifecycle
- Token geldigheid: ~1 uur
- Token type: JWT (weAuthToken cookie)
- Opslag: plaintext in `token.txt` (niet in git)

## Firebase auth (tweede laag)
Gebruikt door `copy_service.py` voor Firestore writes:

```
GET /v1/config/firebase            → { apiKey, projectId, ... }
GET /v1/firebase/token             → { token: <custom_token> }
POST identitytoolkit.googleapis.com/v1/accounts:signInWithCustomToken
    body: { token, returnSecureToken: true }
    → { idToken: <firebase_id_token> }
```

Firebase ID token wordt gebruikt als `Authorization: Bearer <idToken>` header bij Firestore REST calls.

## Grenzen van deze spec
- Geen refresh mechanisme — bij verlopen token opnieuw `get_token.py` uitvoeren
- Geen opslag van credentials anders dan token.txt
- MFA wordt niet expliciet ondersteund (Playwright toont gewoon de loginpagina)
