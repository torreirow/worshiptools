## ADDED Requirements

### Requirement: keep_token.py beheert JWT-levensduur als daemon
`keep_token.py` SHALL als achtergrondproces draaien, elke 60 seconden de resterende geldigheid van het token in `token.txt` controleren, en bij minder dan 10 minuten resterend een silent refresh proberen.

#### Scenario: token heeft meer dan 10 minuten resterend
- **WHEN** de daemon pollt en het token heeft meer dan 600 seconden resterend
- **THEN** doet de daemon niets en wacht tot de volgende poll

#### Scenario: silent refresh slaagt
- **WHEN** het token minder dan 10 minuten resterend heeft en de headless browser een nieuwe weAuthToken cookie ontvangt
- **THEN** schrijft de daemon het nieuwe token naar `token.txt`, overschrijft `auth_state.json` met de nieuwe browser state, en logt een bevestiging

#### Scenario: silent refresh mislukt (sessie verlopen)
- **WHEN** de headless browser redirect naar de loginpagina in plaats van een nieuw token te ontvangen
- **THEN** stuurt de daemon een notify-send notificatie met urgency critical en logt de mislukking

#### Scenario: daemon stopt wanneer shell-PID verdwijnt
- **WHEN** de parent shell-PID niet meer bestaat (gecontroleerd via os.kill(pid, 0))
- **THEN** stopt de daemon zichzelf netjes

#### Scenario: token ontbreekt bij opstarten
- **WHEN** `token.txt` niet bestaat bij het opstarten van de daemon
- **THEN** logt de daemon een fout en stopt

#### Scenario: auth_state.json ontbreekt bij refresh-poging
- **WHEN** `auth_state.json` niet bestaat terwijl een refresh nodig is
- **THEN** stuurt de daemon een notify-send notificatie en slaat de refresh over

### Requirement: wt-keepalive start de daemon vanuit de nix-dev shell
De nix-dev shell SHALL een `wt-keepalive` functie bieden die de daemon start als achtergrondproces, de PID bijhoudt, en een EXIT/HUP/TERM/INT trap instelt.

#### Scenario: wt-keepalive start de daemon
- **WHEN** de gebruiker `wt-keepalive` uitvoert in de nix-dev shell
- **THEN** start de daemon als achtergrondproces en toont de PID

#### Scenario: daemon wordt gestopt bij shell-exit
- **WHEN** de nix-dev shell afsluit via EXIT, HUP, TERM of INT signaal
- **THEN** stuurt de shell `kill $WT_TOKEN_PID` via de trap
