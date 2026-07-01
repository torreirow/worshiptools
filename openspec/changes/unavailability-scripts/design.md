## Context

Er zijn twee nieuwe scripts nodig die gebruikmaken van het blockout-dates systeem in WorshipTools. Het lees-endpoint (`GET /people`) was al gedocumenteerd; het schrijf-endpoint (`PUT /org/{orgId}/account/{accountId}/user/{userId}/meta/blockout-dates`) is vandaag empirisch ontdekt via Playwright-interceptie.

De `ORG`-constante is een nieuw veld dat aan `config.py` wordt toegevoegd naast `ACCOUNT`.

## Goals / Non-Goals

**Goals:**
- Afwezigheid tonen per profiel (alle leden) en per komende dienst
- Afwezigheid wegschrijven voor één of meerdere personen via een JSON-bestand
- Merge-semantiek als default; replace als opt-in

**Non-Goals:**
- Integratie met `assign_service.py` (toekomstige stap)
- Individuele blockout-dates verwijderen (hele array vervangen via `--replace`)
- Afwezigheid instellen namens jezelf (alleen admin-endpoint)

## Decisions

### Persoon opzoeken op naam
Personen worden opgezocht op volledige naam (`firstName + ' ' + lastName`, case-insensitive). Het `id`-veld uit de `/people`-response is het `userId` in het schrijf-endpoint. Alternatief was opzoeken op ID in het JSON-inputbestand, maar namen zijn leesbaarder voor handmatig gebruik.

### Merge-strategie bij `set_unavailability.py`
Het schrijf-endpoint verwacht altijd de volledige array. Bij merge worden bestaande dates eerst opgehaald (`GET /people`), daarna worden duplicaten gefilterd op `(start, end)`-combinatie, en tenslotte wordt de gecombineerde array verstuurd. Met `--replace` wordt de bestaande array volledig genegeerd.

### Servicefilter `--services`
Standaard worden de eerste 10 upcoming services opgehaald (zoals de webapp). Met `--all` wordt de volledige lijst opgevraagd via `?rows=100`. Datumvergelijking: de servicedatum (`times[0]`, alleen datumgedeelte) wordt vergeleken met de `[start, end]`-range van elke blockout (inclusief grenzen).

### ORG-constante in config.py
`ORG = 'e9375fef-cfd4-491b-b83f-4854a3bccc33'` wordt toegevoegd aan `config.py` en `config.example.py`, naast `ACCOUNT`. Beide scripts importeren `from config import ACCOUNT, ORG`.

## Risks / Trade-offs

- **Naamsovereenkomst is fragiel** → Typo in JSON geeft een duidelijke foutmelding met beschikbare namen
- **Merge-deduplicatie op (start, end)** → Als dezelfde periode met een andere reden al bestaat, wint de nieuwe versie niet automatisch; de bestaande blijft staan. Dit is acceptabel voor het huidige gebruik.
- **`GET /people` geeft geen historische blockouts terug** → Dates in het verleden worden gewoon meegetoond; filterlogica zit in `--profiles` (alleen toekomstige).
