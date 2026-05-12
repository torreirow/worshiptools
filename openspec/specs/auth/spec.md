# Spec: Authenticatie

## Doel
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
