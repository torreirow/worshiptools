## 1. get_token.py aanpassen

- [x] 1.1 Voeg na het opslaan van `token.txt` een `await context.storage_state(path='auth_state.json')` aanroep toe

## 2. keep_token.py bouwen

- [x] 2.1 JWT-expiry check: lees `token.txt`, decodeer payload (base64), geef resterende seconden terug
- [x] 2.2 Parent-PID bewaking: sla `os.getppid()` op bij start, controleer elke poll via `os.kill(shell_pid, 0)`
- [x] 2.3 Silent refresh: headless Playwright laadt `planning.worshiptools.com/app/` met `auth_state.json`, wacht op weAuthToken cookie of login-redirect, retourneert nieuw token of None
- [x] 2.4 Notificatie: `subprocess.run(['notify-send', '-u', 'critical', 'WorshipTools', '...'])` bij mislukte refresh
- [x] 2.5 Hoofdlus: poll elke 60s, roep expiry-check aan, bij <600s: probeer refresh, verwerk resultaat, stop bij dode shell-PID
- [x] 2.6 Stop-notificatie: `notify("Token daemon gestopt")` aanroepen bij `ProcessLookupError` (shell-PID verdwenen)

## 3. flake.nix aanpassen

- [x] 3.1 Voeg `wt-keepalive` shell-functie toe aan de zsh `.zshrc` sectie: start daemon, sla PID op in `$WT_TOKEN_PID`, zet `trap "kill \$WT_TOKEN_PID 2>/dev/null" EXIT HUP TERM INT`
- [x] 3.2 Voeg dezelfde functie toe aan de bash sectie (export function)
- [x] 3.3 Voeg regel toe aan `wt-help` banner voor `wt-keepalive`

## 4. .gitignore bijwerken

- [x] 4.1 Voeg `auth_state.json` toe aan `.gitignore`
