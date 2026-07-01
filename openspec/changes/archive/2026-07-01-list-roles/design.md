## Context

`list_members --roles` bouwt een `person → [roles]` mapping. `list_roles.py` bouwt de inverse: `role → [persons]`. Dezelfde drie databronnen worden gebruikt.

## Goals / Non-Goals

**Goals:**
- Toon alle actieve teams, per team de actieve rollen, per rol de leden gesorteerd op achternaam
- Gearchiveerde teams en rollen weglaten

**Non-Goals:**
- Schrijven of muteren
- Filteren op specifiek team of rol

## Decisions

**Bouw rol→leden mapping in twee stappen**
1. `meta/roles` → teams + role UUIDs
2. Per persoon `/org/{orgId}/account/{accountId}/user/{userId}` → hun role UUIDs
Resultaat: `{role_id: [person_name, ...]}` dict

**Gearchiveerde teams/rollen overslaan**
Leden kunnen aan gearchiveerde rollen gekoppeld zijn — die worden niet getoond.

**Één call per persoon, zelfde patroon als list_members**
N calls voor N leden. Acceptabel bij <100 leden.

## Risks / Trade-offs

**Token verlopen** → bestaande 401-afhandeling volstaat.
