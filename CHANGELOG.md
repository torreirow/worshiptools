# Changelog

All notable changes to this project will be documented in this file.
Format: [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)

## NEXT VERSION

### Added
- **CSV roster to JSON** (`create_roster_json.py`): converts an EGH roster CSV to an assignments JSON file ready for `assign_service.py`.
  - Looks up service IDs by date via the WorshipTools API
  - Builds service name (`Team <nr> - <Spreker>`), notes, and role assignments per row
  - Skips external speakers (not in the member list) silently
  - Merges multiple Worship Leader columns into one assignment
  - Supports `--dry-run` to preview JSON without writing a file
  - Validates the token upfront via `GET /account` before processing

- **Service metadata update** (`assign_service.py`): in addition to assigning people to roles, the script now also writes `service_name` and `notes` from the JSON to the Firestore cuelist document.
  - Uses a masked Firestore PATCH — existing songs and cues are never overwritten
  - Firebase auth is only performed when at least one entry has metadata fields
  - Empty or absent fields are skipped
