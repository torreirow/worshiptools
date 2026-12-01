## 1. Databouw

- [x] 1.1 Haal alle leden op via `GET /people` en bouw `{person_id: full_name}` dict
- [x] 1.2 Haal teams/rollen op via `GET /meta/roles` (filter archived)
- [x] 1.3 Haal per lid de role UUIDs op via `/org/{orgId}/account/{accountId}/user/{personId}` en bouw `{role_id: [full_name, ...]}` dict

## 2. Output

- [x] 2.1 Druk per actief team de actieve rollen af, met per rol de leden ingeslagen (gesorteerd op naam); toon rol ook als er geen leden zijn
