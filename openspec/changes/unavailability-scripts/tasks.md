## 1. Configuratie

- [x] 1.1 Voeg `ORG = 'e9375fef-cfd4-491b-b83f-4854a3bccc33'` toe aan `config.py`
- [x] 1.2 Voeg `ORG = '<org-id>'` toe aan `config.example.py` met commentaar

## 2. list_unavailability.py — gedeelde basis

- [x] 2.1 Maak `list_unavailability.py` aan met `load_token()` en `wt_get()` helpers (zelfde patroon als bestaande scripts)
- [x] 2.2 Implementeer `fetch_people(token)` → dict van `id → {name, blockoutDates}`
- [x] 2.3 Implementeer `fetch_services(token, all=False)` → lijst van `{id, name, date}` (parse `times[0]` naar datumstring)
- [x] 2.4 Implementeer `date_in_range(date_str, start, end)` hulpfunctie voor datumvergelijking

## 3. list_unavailability.py — modus --profiles

- [x] 3.1 Implementeer `show_profiles(people)`: toon per lid toekomstige blockout-periodes, gesorteerd op achternaam
- [x] 3.2 Sla leden over zonder toekomstige blockouts

## 4. list_unavailability.py — modus --services

- [x] 4.1 Implementeer `show_services(services, people)`: toon per dienst de lijst van afwezige leden
- [x] 4.2 Toon `<none>` als geen enkel lid afwezig is voor die dienst
- [x] 4.3 Voeg `--all` vlag toe die `rows=100` meegeeft aan de service-query

## 5. list_unavailability.py — CLI en foutafhandeling

- [x] 5.1 Voeg `argparse` toe met verplichte keuze `--profiles` of `--services`, plus optionele `--all`
- [x] 5.2 Toon foutmelding bij verlopen token (401) met instructie om `get_token.py` te draaien

## 6. set_unavailability.py — basis en persoon opzoeken

- [x] 6.1 Maak `set_unavailability.py` aan met `load_token()`, `wt_get()` en `wt_put()` helpers
- [x] 6.2 Implementeer `load_json(path)` met validatie van het invoerformaat; geef duidelijke foutmelding bij ongeldig JSON
- [x] 6.3 Implementeer `find_person(name, people)` met case-insensitieve naamsovereenkomst; toon beschikbare namen bij geen match

## 7. set_unavailability.py — merge en replace logica

- [x] 7.1 Implementeer merge-logica: haal bestaande blockouts op, filter duplicaten op `(start, end)`, combineer arrays
- [x] 7.2 Implementeer `--replace` vlag die bestaande blockouts negeert
- [x] 7.3 Implementeer `put_blockout_dates(token, user_id, dates)` via `PUT /org/{orgId}/account/{accountId}/user/{userId}/meta/blockout-dates`

## 8. set_unavailability.py — CLI en foutafhandeling

- [x] 8.1 Voeg `argparse` toe met verplicht positional argument `json_file` en optionele `--replace` vlag
- [x] 8.2 Verwerk alle personen in het bestand; ga door bij onbekende namen (toon fout per persoon, stop niet)
- [x] 8.3 Toon per persoon het resultaat (succesvol of fout) en een samenvatting aan het einde
- [x] 8.4 Toon foutmelding bij verlopen token (401) met instructie om `get_token.py` te draaien
