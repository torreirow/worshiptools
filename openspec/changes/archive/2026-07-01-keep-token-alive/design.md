## Context

Het WorshipTools JWT token (`weAuthToken`) is RS256-gesigneerd, 60 minuten geldig, en wordt als session cookie gezet (expires=-1). Er is geen server-side refresh endpoint. De enige manier om een nieuw token te krijgen is via browser-login op `auth.worshiptools.com`.

Playwright's `storage_state` slaat cookies én localStorage op — ook session cookies. Als de auth-server een langere server-side sessie bijhoudt (wat onbekend is), kan een headless browser met die state een nieuw JWT ophalen zonder dat de gebruiker iets hoeft te doen.

De daemon draait als child-process van de nix-dev shell. Wanneer die shell sterft (clean exit, tmux kill-pane, crash), moet de daemon zichzelf opruimen.

## Goals / Non-Goals

**Goals:**
- Automatisch token vernieuwen zolang de browser state geldig is
- Notificeren via D-Bus (notify-send) als silent refresh mislukt
- Daemon sterft mee als de nix-dev shell stopt, ongeacht hoe die stopt
- Geen opgeslagen credentials — alleen browser state

**Non-Goals:**
- Volledig headless login met email/wachtwoord
- Werken buiten de nix-dev shell om
- Notificatie-actie (geen klikbare knop in de notificatie)

## Decisions

**Parent-PID bewaking als primaire kill-methode**
De daemon slaat bij opstarten de shell-PID op (`os.getppid()`) en controleert elke poll of die nog bestaat via `os.kill(shell_pid, 0)`. Dit werkt voor alle kill-scenario's: clean exit, tmux kill-pane, SIGKILL. EXIT trap in de shell is aanvullend als snelste pad bij nette exit.

**EXIT trap + shell-functie in flake.nix**
`wt-keepalive` wordt als shell-functie geïnjecteerd via de bestaande `.zshrc` override (ZDOTDIR-truc) voor zsh en via een extra functie-export voor bash. De functie start de daemon, slaat de PID op en zet `trap "kill $WT_TOKEN_PID" EXIT HUP TERM INT` — die laatste drie signalen vangen ook Ctrl-C en SIGHUP van tmux.

**Silent refresh: navigeer naar planning-app, niet naar login**
De headless browser laadt `https://planning.worshiptools.com/app/` met de opgeslagen state. Als de sessie geldig is, wordt een verse `weAuthToken` cookie gezet bij page load. Als de pagina naar `/login` redirect, is de sessie verlopen → failure.

**Notify-send voor notificaties**
Direct beschikbaar op alle freedesktop.org systemen inclusief Hyprland. Geen dbus-python dependency nodig. Urgency `critical` zodat de notificatie niet vanzelf verdwijnt bij mako/dunst.

**auth_state.json buiten git**
Bevat sessieinformatie. Toegevoegd aan `.gitignore` naast `token.txt` en `config.py`.

## Risks / Trade-offs

**Silent refresh werkt mogelijk niet altijd** → Mitigation: fallback naar notify-send; gebruiker voert dan handmatig `get_token.py` uit. Na succesvolle refresh wordt `auth_state.json` overschreven met de nieuwe state.

**auth_state.json bevat sessiedata** → Trade-off: lokaal opgeslagen, niet in git, zelfde risicoprofiel als `token.txt`.

**Daemon poll-interval van 60s** → Trade-off: maximaal 60s vertraging bij detectie van dode shell. Acceptabel.

**Token net verlopen bij opstarten daemon** → Mitigation: daemon controleert direct bij start en notificeert meteen als token al verlopen is.
