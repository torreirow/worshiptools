## 1. Verify assignment API

- [x] 1.1 Intercept browser network traffic to discover the assignment endpoint
        → Found: POST /v1/account/{id}/service/{serviceId}/people
           Body: {"user": person_id, "role": role_id} → 201: {"id": assignment_id}
- [x] 1.2 Document the request/response shape
        → Idempotent: same person+role returns existing ID, no duplicate created
        → GET /service/{id}/people returns 405 — no readback available
- [x] 1.3 Update design.md with findings
        → Full design rewrite: REST only, no Firestore, no Firebase auth needed

## 2. Create assign_service.py

- [x] 2.1 Create `assign_service.py` with `load_token()`, `wt_get()`, `wt_post()` and `main()`
- [x] 2.2 Implement JSON input file loading and validation
- [x] 2.3 Implement name-to-ID resolution via `GET /people`
- [x] 2.4 Implement team/role name-to-ID resolution via `GET /meta/roles`
- [x] 2.5 Implement assignment: POST /service/{id}/people for each person+role
- [x] 2.6 Implement stdout report (assigned / name not found / team or role not found)
- [x] 2.7 Add error handling: expired token, duplicate names, unknown team/role

## 3. Create assignments.example.json

- [x] 3.1 Create `assignments.example.json` with a representative example

## 4. Verification

- [x] 4.1 Test happy path: assign a person to a role in a test service
- [x] 4.2 Test idempotency: run script twice, verify second run succeeds without error
- [x] 4.3 Test error case: unknown person name in JSON
- [x] 4.4 Test error case: unknown team name or role name in JSON
- [x] 4.5 Update `README.md` with usage instructions for `assign_service.py`
