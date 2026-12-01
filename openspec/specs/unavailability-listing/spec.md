## Purpose

Toont wie niet beschikbaar is, per persoon of per komende dienst, zodat een roostermaker afwezigheid ziet voordat hij iemand inplant.

## Requirements

### Requirement: Afwezigheid tonen per profiel
Het script `list_unavailability.py --profiles` SHALL alle leden tonen met hun toekomstige blockout-datums, gesorteerd op achternaam. Leden zonder toekomstige blockouts worden overgeslagen.

#### Scenario: Leden met toekomstige blockouts
- **WHEN** `--profiles` wordt uitgevoerd
- **THEN** toont het script per lid de naam gevolgd door alle blockout-periodes (start – eind, reden indien aanwezig), alleen voor datums op of na vandaag

#### Scenario: Geen toekomstige blockouts
- **WHEN** een lid geen blockout-datums heeft die op of na vandaag vallen
- **THEN** wordt dat lid niet getoond in de output

### Requirement: Afwezigheid tonen per komende dienst
Het script `list_unavailability.py --services` SHALL per komende dienst tonen welke leden niet beschikbaar zijn. Elke dienst wordt altijd getoond, ook als niemand afwezig is.

#### Scenario: Standaard tien diensten
- **WHEN** `--services` wordt uitgevoerd zonder extra vlaggen
- **THEN** worden de eerste 10 upcoming services getoond

#### Scenario: Alle diensten tonen
- **WHEN** `--services --all` wordt uitgevoerd
- **THEN** worden alle beschikbare upcoming services getoond

#### Scenario: Leden afwezig voor een dienst
- **WHEN** een lid een blockout-periode heeft die de servicedatum omvat (inclusief grenzen)
- **THEN** wordt dat lid getoond onder de betreffende dienst met naam en blockout-periode

#### Scenario: Niemand afwezig voor een dienst
- **WHEN** geen enkel lid een blockout heeft die de servicedatum overlapt
- **THEN** wordt de dienst getoond met `<none>` als afwezigenlijst
