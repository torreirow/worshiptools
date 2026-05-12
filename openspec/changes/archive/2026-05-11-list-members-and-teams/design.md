## Context

De bestaande scripts (`scrape_services.py`, `copy_service.py`) lezen organisatiedata via
`GET /v1/account/{accountId}/service` en Firestore. Voor leden en teams zijn vergelijkbare
REST-endpoints waarschijnlijk aanwezig, maar de exacte paden zijn nog niet geverifieerd.

Beide scripts volgen exact hetzelfde patroon als `scrape_services.py`:
token uit `token.txt` laden → REST-aanroep → output naar stdout.

## Goals / Non-Goals

**Goals:**
- `list_members.py`: toon alle leden van de EGH organisatie (naam + user-ID)
- `list_teams.py`: toon alle vaste Teams met naam, ID en rollen
- Zelfde auth-flow en codepatroon als bestaande scripts
- Bruikbaar als input voor toekomstige scripts (bijv. mensen toewijzen aan diensten)

**Non-Goals:**
- Geen schrijfoperaties naar API of Firestore
- Geen filtering, zoeken of paginering
- Geen wijzigingen aan bestaande scripts

## Decisions

### 1. REST API boven Firestore voor lezen

**Besluit:** REST API gebruiken, niet Firestore.

**Reden:** Bestaande leesscripts gebruiken allemaal de REST API. Firestore is alleen voor
schrijven gebruikt. REST is eenvoudiger (geen Firebase auth-stap nodig).

**Alternatief overwogen:** Firestore lezen via persons-velden in cuelists — maar dat geeft
alleen mensen die al ingepland zijn geweest, niet alle leden.

### 2. Endpoint-verkenning als eerste taak

**Besluit:** De exacte API-paden voor leden en teams worden bepaald door een handmatige
`curl`-verkenning als eerste implementatiestap, niet vastgelegd in dit design.

**Kandidaat-endpoints:**
```
Leden:
  GET /v1/account/{id}/member
  GET /v1/account/{id}/people
  GET /v1/account/{id}/meta/members

Teams:
  GET /v1/account/{id}/meta/groups
  GET /v1/account/{id}/meta/teams
  GET /v1/account/{id}/team
```

**Reden:** WorshipTools heeft geen publieke API-documentatie. Blindweg implementeren
zonder de response-shape te kennen leidt tot wegwerp-code.

### 3. Zelfde codestructuur als scrape_services.py

**Besluit:** Beide scripts volgen de structuur van `scrape_services.py`:
- `load_token()` functie
- `wt_get(path, token)` helper
- `main()` met directe stdout output
- `if __name__ == '__main__': main()`

**Auth header:**
```
Authorization: Bearer <weAuthToken uit token.txt>
Accept: application/json
```

## Risks / Trade-offs

**[Onbekende API-endpoints] → Mitigation:** Eerst verkennen met `curl` voor implementatie.
Als endpoints niet bestaan, onderzoeken of Firestore een alternatief biedt.

**[Paginering] → Mitigation:** Als de API pagineert (bijv. bij grote ledenlijsten), in de
implementatie rekening mee houden door een `rows` of `limit` parameter te inspecteren.

**[Token verlopen] → Mitigation:** Zelfde foutmelding als bestaande scripts: verwijzing naar
`get_token.py`.

## Open Questions

- Wat is het exacte pad voor de ledenlijst? (oplossen in taak 1)
- Wat is het exacte pad voor de teams/groepen? (oplossen in taak 1)
- Bevatten team-responses ook de leden-IDs per team, of alleen team-metadata?
