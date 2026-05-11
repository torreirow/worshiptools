# WorshipTools Planning Scripts

Python scripts om diensten in [WorshipTools Planning](https://planning.worshiptools.com) te bekijken en te kopiëren, zonder de browser te hoeven gebruiken.

## Vereisten

- Nix (voor de development omgeving)
- Een WorshipTools account met toegang tot de EGH organisatie

## Installatie

```bash
git clone <repo>
cd worshiptools
```

De eerste keer dat je een script uitvoert downloadt Nix automatisch alle dependencies (Python, Playwright, Chromium).

Kopieer daarna het configuratiebestand en vul je account ID in:

```bash
cp config.example.py config.py
# pas ACCOUNT aan in config.py (zie output van get_token.py)
```

## Gebruik

### Stap 1 — Inloggen

```bash
nix develop --command python get_token.py
```

Er opent een browservenster. Log in met je WorshipTools account. Het token wordt automatisch opgeslagen in `token.txt` en de beschikbare organisaties worden getoond.

> Het token is ~1 uur geldig. Voer `get_token.py` opnieuw uit als je een foutmelding krijgt.

---

### Stap 2 — Upcoming services bekijken

```bash
nix develop --command python scrape_services.py
```

Toont alle aankomende diensten met datum, naam, service ID, en aantal bevestigde/wachtende/afgewezen deelnemers.

Voorbeeld output:
```
=== EGH Upcoming Services (7) ===

📅 zo 17 mei 2026 10:00
   Team 1 - Simeon van Dam  [Zondagmorgen]
   5b557006-2c57-4dec-9e58-675cfb542654
   Songs: 9  ✅ 8  ⏳ 0  ❌ 2
```

---

### Stap 3 — Dienst kopiëren

```bash
nix develop --command python copy_service.py <source_id> <YYYY-MM-DD>
```

Kopieert een bestaande dienst naar een nieuwe datum. De service items (songs, cues) worden meegekopieerd. Naam en notities worden ingesteld als invultemplate:

- **Service Name:** `Team <nr> - <Spreker>`
- **Notes:** `Team <nr>` / `<bijzonderheden hier>`
- Toegewezen mensen worden **niet** meegekopieerd

Voorbeeld:
```bash
nix develop --command python copy_service.py \
  7ce06886-72e1-460a-ae1c-714ec76c76a2 \
  2026-07-05
```

## Bestandsoverzicht

| Bestand | Omschrijving |
|---------|-------------|
| `get_token.py` | Opent browser voor inloggen, slaat token op |
| `scrape_services.py` | Toont upcoming services |
| `copy_service.py` | Kopieert een dienst naar een nieuwe datum |
| `flake.nix` | Nix development omgeving (Python + Playwright) |
| `config.py` | Account ID (organization) *(niet in git)* |
| `config.example.py` | Voorbeeld configuratie |
| `token.txt` | Opgeslagen auth token *(niet in git)* |

## Technische achtergrond

De scripts maken gebruik van twee APIs:

- **`api.worship.tools/v1`** — REST API voor het lezen van diensten
- **Firebase Firestore** (`worship-extreme-datastore`) — voor het schrijven van diensten

Authenticatie verloopt via een `weAuthToken` JWT die wordt uitgewisseld voor een Firebase custom token via `/firebase/token`.
