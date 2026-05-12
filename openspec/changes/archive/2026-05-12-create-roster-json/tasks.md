## 1. Script aanmaken en basis

- [x] 1.1 Maak `create_roster_json.py` aan met `load_token()`, `wt_get()` en CLI-argument verwerking (input CSV-bestand)
- [x] 1.2 Implementeer CSV-lezer: lees alle rijen, sla lege rijen (geen datum) over
- [x] 1.3 Implementeer datum-parsing: onderscheid ISO-formaat (`2026-07-05`) en tekst-formaat (`zondag 5 juli 2026`), normaliseer naar `YYYY-MM-DD`

## 2. API-lookups

- [x] 2.1 Implementeer ledenlijst ophalen via `GET /people` en opbouwen van een naam-set voor spreker-filtering
- [x] 2.2 Implementeer service-lookup: haal alle upcoming services op en bouw een datum→service mapping (`times[0][:10]` als sleutel)
- [x] 2.3 Voeg waarschuwing toe voor datum niet gevonden (`service_id: null`) en voor meerdere matches op één datum

## 3. Inhoud opbouwen per rij

- [x] 3.1 Implementeer `service_name` opbouw: `"Team <Team> - <Spreker>"`
- [x] 3.2 Implementeer `notes` opbouw: `"Team <Team>"` + optionele regels voor Note1, `"Projectcollecte: <waarde>"`, Note2, Note3 (lege velden weglaten)
- [x] 3.3 Implementeer assignments opbouw: map alle 9 kolommen naar team/rol-entries, lege cellen overslaan
- [x] 3.4 Implementeer Worship Leader samenvoegen: Worship leader1/2/3 in één assignment met meerdere persons
- [x] 3.5 Implementeer Spreker-filtering: voeg Spreker-assignment alleen toe als naam in ledenlijst staat

## 4. Output

- [x] 4.1 Schrijf de volledige JSON naar `<input-bestandsnaam>.json` (extensie vervangen)
- [x] 4.2 Toon samenvattende output op stdout: aantal verwerkte diensten, aantal niet-gematchte datums, outputbestand

## 5. Verificatie

- [x] 5.1 Test met `egh-rooster-2026-05.csv` — controleer dat alle 8 diensten in de JSON staan
- [x] 5.2 Controleer dat externe sprekers niet in assignments verschijnen
- [x] 5.3 Controleer dat lege Worship leader-slots correct worden overgeslagen
- [x] 5.4 Voer `assign_service.py egh-rooster-2026-05.json` uit op één dienst en controleer de output

## 6. Uitbreidingen

- [x] 6.1 Implementeer `validate_token()`: test token vooraf via `GET /account`, stop direct bij 401 met duidelijke melding
- [x] 6.2 Implementeer `--dry-run` optie: print JSON naar stdout, schrijf geen bestand
- [x] 6.3 Test `--dry-run` met `egh-rooster-2026-05.csv`
