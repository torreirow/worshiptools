## 1. API-verkenning

- [x] 1.1 Verken de WorshipTools API met `curl` en de bestaande token: zoek het juiste endpoint voor de ledenlijst (kandidaten: `/v1/account/{id}/member`, `/v1/account/{id}/people`)
- [x] 1.2 Verken het juiste endpoint voor de teamlijst (kandidaten: `/v1/account/{id}/meta/groups`, `/v1/account/{id}/meta/teams`, `/v1/account/{id}/team`)
- [x] 1.3 Noteer de response-shape van beide endpoints (veldnamen voor ID, naam, rollen)

## 2. list_members.py

- [x] 2.1 Maak `list_members.py` aan met `load_token()`, `wt_get()` en `main()` — zelfde structuur als `scrape_services.py`
- [x] 2.2 Implementeer het ophalen van leden via het gevonden endpoint
- [x] 2.3 Implementeer de stdout-output: user-ID + naam, gesorteerd op naam
- [x] 2.4 Voeg foutafhandeling toe voor ontbrekend of verlopen token

## 3. list_teams.py

- [x] 3.1 Maak `list_teams.py` aan met `load_token()`, `wt_get()` en `main()`
- [x] 3.2 Implementeer het ophalen van teams via het gevonden endpoint
- [x] 3.3 Implementeer de stdout-output: teamnaam, team-ID, en rollen (indien beschikbaar in response)
- [x] 3.4 Voeg foutafhandeling toe voor ontbrekend of verlopen token

## 4. Verificatie

- [x] 4.1 Test `list_members.py` met een geldige token — controleer dat alle bekende EGH-leden verschijnen
- [x] 4.2 Test `list_teams.py` met een geldige token — controleer dat "Leiding & Woord", "Ministry", "Tech Team", "Worship Team" verschijnen
- [x] 4.3 Update `README.md` met gebruiksinstructies voor beide scripts
