# Reference case

The happy path is May 2026 from `Rooster 2026`, captured in
`reference-rooster-2026-05.json` in the repo root. Regenerate and diff with:

```bash
nix develop --command python roster_from_xlsx.py "Sprekersrooster EGH.xlsx" \
    --from 2026-05-01 --to 2026-05-31 --dry-run
```

Expected: 5 entries, 63 assignments, 110 person-slots, and **zero mapping warnings** — no
unresolved name, no unknown team, no forbidden column. A live run additionally reports
`geen dienst gevonden voor deze datum` for all five dates, because May 2026 is in the past
and the service endpoint is Solr-backed (upcoming services only). Those five are expected.

## Why May 2026 and not July 2026

The task list originally named July 2026 so the output could be compared with
`egh-rooster-2026-07.json`. That comparison does not hold: the workbook has been edited
since that file was produced, so the two disagree on content (for 2026-07-05 the workbook
now says speaker Geert Mollema and Team 3, while the JSON says `Team 2 - onbekend`). The
JSON is a snapshot of an older workbook, not a reference for the current one.

May 2026 is used instead because it is the last complete stretch of the standard layout and
exercises every mechanism in one range:

| What it covers | Where |
|---|---|
| team expansion for all three teams | Team 2 (05-03, 05-24), Team 3 (05-10, 05-31), Team 1 (05-17) |
| diacritic alias variants | `Jaír` U+00ED (05-03) and `Jaïr` U+00EF (05-24) both → `Jair Poel` |
| positional `Video Regie` | `Robert / Joshua` → Regie video / Camera Operator; `Coen / Jaïr` (05-24) |
| ministry flag on | `JA` on 05-17 → `Ministry / Ministry` |
| ministry flag off | empty on the other four dates → no Ministry assignment |
| service account merge | `Scherm` person + `Media PC EGH` in one `Tech Team / Media` |
| unconditional service account | `Teams Worship` on all five |
| notes order | 05-24: team, `Dienst`, `Onderwerp`, `Projectcollecte: `, `Directe Bijzonderheden` |
| speaker as member | `Bertwin` (05-24), `Maaike van der Toorren` (05-31) → Spreker assignment |
| speaker as external | `Arjen Verboom` (05-03), `Noah vd Vegt` (05-10) → name only, no warning |

`service_id` is `null` in the fixture for the reason above. The service lookup itself is
verified separately against a future date that does have a service in WorshipTools.

Two names in this fixture were corrected after validating the mapping against the live member
list: WorshipTools uses `Robert in 't Veld` with an **ASCII** apostrophe (the U+2019 variant in
`egh-rooster-2026-07.json` is the broken one), and `Lars Van der Ven` with a **capital V**.

The fixture was regenerated on 2026-08-23 after the team line-ups were supplied and the roles
were taken from the permanent Worship Team roles in WorshipTools. It went from 38 to 63
assignments, because a team member is now scheduled in every role they hold: Mark Dollekamp
appears in 4 roles on 05-10 and 05-31, Yoshi Van Dijk in 4 on 05-17.

## Warning paths

Covered by the range 2026-08-23 to 2026-09-30, which is expected to produce exactly five
warnings:

```
2026-08-23  Muziek Leiding / Aanspreekpunt   'Wieteke' is geen bekend team
2026-08-23  Muziek ondersteuning             kolom niet in gebruik: 'Edith, Jiska'
2026-08-30  Muziek Leiding / Aanspreekpunt   'Edith' is geen bekend team
2026-08-30  Muziek ondersteuning             kolom niet in gebruik: 'Danila, Elianne, Yoshi'
2026-09-27  Muziek Leiding / Aanspreekpunt   leeg is geen bekend team
```

The two August dates are the summer layout, which is out of scope by design. 2026-09-20 also
covers the placeholder path: `Video Regie` = `Robert / ntb` yields a `Camera Operator`
assignment with an empty `persons` list and no warning.
