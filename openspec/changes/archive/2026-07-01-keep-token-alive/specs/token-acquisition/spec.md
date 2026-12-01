## MODIFIED Requirements

### Requirement: get_token.py slaat browser state op na login
`get_token.py` SHALL na het opslaan van `token.txt` ook de volledige Playwright browser state opslaan in `auth_state.json` zodat een latere headless refresh mogelijk is.

#### Scenario: browser state wordt opgeslagen na succesvolle login
- **WHEN** `get_token.py` een geldig token heeft ontvangen en opgeslagen in `token.txt`
- **THEN** slaat het script ook de Playwright storage_state op in `auth_state.json` in dezelfde directory
