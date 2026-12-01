## Why

Het WorshipTools JWT token verloopt na 60 minuten. Momenteel moet de gebruiker handmatig `get_token.py` uitvoeren — ook midden in een werksessie. Een achtergrondproces kan het token automatisch vernieuwen zolang de nix-dev shell actief is.

## What Changes

- `get_token.py` slaat na login ook de volledige Playwright browser state op in `auth_state.json` (cookies + localStorage), zodat een headless refresh mogelijk is zonder opnieuw in te loggen
- Nieuw script `keep_token.py`: daemon die elke 60 seconden de JWT-expiry controleert, bij minder dan 10 minuten resterend een silent headless refresh probeert, en bij mislukking een desktop-notificatie stuurt via `notify-send`
- `flake.nix` krijgt een `wt-keepalive` shell-functie die de daemon start, de PID bijhoudt en een EXIT trap instelt
- `auth_state.json` wordt toegevoegd aan `.gitignore`

## Capabilities

### New Capabilities
- `token-daemon`: Achtergrondproces dat JWT-expiry bewaakt, silent refresh uitvoert via opgeslagen browser state, en bij mislukking notificeert via D-Bus (notify-send)

### Modified Capabilities
- `token-acquisition`: `get_token.py` slaat voortaan ook `auth_state.json` op naast `token.txt`

## Impact

- Wijzigt: `get_token.py`, `flake.nix`, `.gitignore`
- Voegt toe: `keep_token.py`, `auth_state.json` (runtime, niet in git)
- Raakt auth flow: ja — `auth_state.json` bevat browser state inclusief sessieen
- Dependency: `notify-send` (standaard aanwezig op freedesktop.org systemen)
- Geen nieuwe Python dependencies — Playwright is al aanwezig
