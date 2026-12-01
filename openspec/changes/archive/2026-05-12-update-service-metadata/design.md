## Context

`assign_service.py` reads a JSON roster file (produced by `create_roster_json.py`) and assigns people to roles in WorshipTools via the REST API. Each JSON entry already contains `service_name` and `notes` fields, but these are currently unused — the Firestore cuelist document retains its template placeholders after the script runs.

`copy_service.py` already contains the full Firebase auth flow needed to write to Firestore. That pattern is reused here.

## Goals / Non-Goals

**Goals:**
- Write `service_name` → `name` field of the Firestore cuelist document
- Write `notes` → `service.notes` field of the Firestore cuelist document
- Skip write if the field is absent or empty in the JSON
- Reuse the existing Firebase auth pattern from `copy_service.py`

**Non-Goals:**
- Changing `create_roster_json.py` — its output format is unchanged
- Writing any other Firestore fields (items, times, type, etc.)
- Creating a separate script — this is an extension of `assign_service.py`

## Decisions

### 1. Firebase auth only when needed

**Decision:** Obtain a Firebase ID token only if at least one entry has a non-empty `service_name` or `notes`. Skip the auth step entirely if all entries lack these fields.

**Rationale:** Avoids an unnecessary network round-trip for users who run `assign_service.py` with minimal JSON (only `service_id` + `assignments`).

### 2. Partial PATCH via Firestore field mask

**Decision:** Use Firestore's `updateMask.fieldPaths` query parameter to write only `name` and/or `service.notes`, leaving all other fields (items, times, type, etc.) untouched.

**Rationale:** A full PATCH would require reading the document first to avoid overwriting existing data (songs, cues). A masked PATCH is atomic and safe.

Field paths:
- `name` → top-level field
- `service.notes` → nested field via dot notation

### 3. Volgorde notes

The `notes` string is taken as-is from the JSON. `create_roster_json.py` already constructs it in the correct order:
```
Team <nr>
Note1
Projectcollecte: <waarde>
Note2
Note3
```
`assign_service.py` does not reconstruct or validate this order.

### 4. Error handling

A Firestore PATCH failure (non-200) prints a warning and continues — it does not abort the people-assignment step. The two operations are independent.

## Risks / Trade-offs

**[Token expiry during long runs]** → Firebase ID token is valid ~1 hour. For large rosters this is not a concern (< 10 services typical). Mitigation: obtain token once at the start, reuse for all PATCH calls.

**[Field mask syntax]** → Firestore field mask for nested fields uses dot notation (`service.notes`). Verified pattern from `copy_service.py`. Risk is low.

**[Partial write on error]** → If name is written but people-assignment fails, name is already set in Firestore. Acceptable: name/notes are low-risk metadata; people-assignment errors are reported separately.
