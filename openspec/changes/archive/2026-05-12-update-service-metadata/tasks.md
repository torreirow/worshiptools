## 1. Firebase auth integratie

- [x] 1.1 Voeg `get_firebase_token()` toe aan `assign_service.py` (zelfde patroon als `copy_service.py`: `GET /config/firebase` + `GET /firebase/token` + `signInWithCustomToken`)
- [x] 1.2 Roep `get_firebase_token()` alleen aan als ten minste één entry een niet-lege `service_name` of `notes` heeft

## 2. Firestore PATCH implementatie

- [x] 2.1 Implementeer `update_service_metadata(service_id, service_name, notes, fb_id_token)`: bouw het masked PATCH-verzoek op met `updateMask.fieldPaths`
- [x] 2.2 Schrijf `name` alleen als `service_name` niet leeg is
- [x] 2.3 Schrijf `service.notes` alleen als `notes` niet leeg is
- [x] 2.4 Bij fout (non-200): print waarschuwing en ga door

## 3. Integratie in assign_service.py

- [x] 3.1 Roep `update_service_metadata()` aan per entry vóór of na de people-assignment (volgorde maakt niet uit)
- [x] 3.2 Toon in de output welke velden zijn bijgewerkt (naam, notes) naast de bestaande assignment-output

## 4. Verificatie

- [x] 4.1 Test met `egh-rooster-2026-07.json` op dienst 5 juli: controleer dat `name` en `notes` correct zijn bijgewerkt in WorshipTools
- [x] 4.2 Test met een entry zonder `service_name`/`notes`: controleer dat Firebase auth niet wordt aangeroepen
- [x] 4.3 Controleer dat bestaande items/songs in de cuelist niet worden overschreven
