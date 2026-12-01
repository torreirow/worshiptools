## Context

`list_members.py` haalt leden op via `GET /account/{accountId}/people`. Via Playwright-interceptie van de webapp is een ongedocumenteerd endpoint ontdekt dat permanente rolkoppelingen per persoon retourneert:

```
GET /v1/org/{orgId}/account/{accountId}/user/{userId}
→ { roles: [role_uuid, ...], data: { id, firstName, lastName, ... }, ... }
```

Dit endpoint geeft de vaste organisatorische rolkoppelingen — dezelfde data die de GUI toont op het "Roles" tabblad van een persoonsprofiel.

## Goals / Non-Goals

**Goals:**
- `--roles` vlag die per lid de permanente team/rol-toewijzingen toont
- Geen UUIDs in de output
- Geen Firebase auth nodig — puur REST

**Non-Goals:**
- Service-specifieke (tijdelijke) rolkoppelingen
- Schrijven of muteren van toewijzingen

## Decisions

**Org-endpoint als databron**
`GET /org/{orgId}/account/{accountId}/user/{userId}` retourneert een `roles` array met role UUIDs die de permanente toewijzingen bevatten. Dit is de directe bron — geen aggregatie over diensten nodig.

**Één call per persoon**
Er is geen batch-endpoint. Voor N leden zijn N calls nodig. Bij 47 leden is dit acceptabel (~5-10 seconden).

**Rol-lookup via `meta/roles`**
Eenmalig ophalen en als `{role_id: (team_name, role_name)}` dict bijhouden. Gearchiveerde rollen worden meegenomen (iemand kan aan een gearchiveerde rol gekoppeld zijn).

**`ORG` uit config**
De org ID staat al in `config.py` (toegevoegd voor het blockout-endpoint). Hergebruik zonder wijziging.

## Risks / Trade-offs

**Token verlopen tijdens uitvoering** → Mitigation: bestaande 401-foutafhandeling volstaat.

**Onbekende role_id** → Mitigation: stil overslaan (gearchiveerde rol niet in `meta/roles`).

**N API calls** → Trade-off: sequentieel, geen rate-limit issues verwacht bij <100 leden.

## Migration Plan

Geen migratie nodig. `--roles` is een additionele vlag; bestaand gedrag zonder vlag wijzigt niet.
