# Panda Land — API

All devices talk to the backend over **HTTP + JSON** on the local Wi-Fi.

- Base URL: `http://<PC-IP>:8000`
- Devices (ESP32, tablet, TV) send their key in the header: `X-Device-Key: <api_key>`
- Staff pages (cashier, admin) send a login token: `Authorization: Bearer <token>`
- Card UIDs and passwords are always sent in the **body**, never in the URL.
- Every request that changes points must include a unique `request_id`
  (if the same `request_id` arrives twice, the backend returns the first answer and does not charge again).
- Cards are **never deleted**, only blocked.

### Staff auth

- A staff member (admin or cashier) logs in with `POST /api/login` and gets a **token**.
- Every staff request sends it: `Authorization: Bearer <token>`.
- A token works for **12 hours**. It is kept **in memory** only: after a server restart, everyone logs in again.
- Missing, unknown or expired token → `401 { "ok": false, "error": "unauthorized" }`.
- Logged in but the role is not allowed → `403 { "ok": false, "error": "forbidden" }`.
- Passwords are stored only as **bcrypt** hashes, never in plain text, never in the logs.
- **First admin:** when the `users` table is empty, the server creates the user `admin` (role `admin`)
  from the environment variable `PANDA_ADMIN_PASSWORD`. Without it, the server stops with a message.
  Once users exist, the variable is ignored.

## Status codes

| Code | Meaning |
|---|---|
| 200 | OK |
| 400 | Bad request (missing or wrong data) |
| 401 | Unknown device or not logged in |
| 402 | Not enough points |
| 403 | Forbidden (card blocked, wrong role) |
| 404 | Not found (unknown card) |
| 409 | Not allowed now (already exists, zone full, session already active, after closing time) |

## Endpoints

| # | Method | URL | Who calls it | Status |
|---|---|---|---|---|
| 1 | POST | `/api/machine/tap` | ESP32 (machine) | ✅ defined |
| 2 | POST | `/api/zone/card` | Zone tablet | ✅ defined |
| 3 | POST | `/api/zone/enter` | Zone tablet | ✅ defined |
| 4 | POST | `/api/zone/exit` | Zone tablet | ✅ defined |
| 5 | POST | `/api/cinema/tap` | ESP32 (cinema door) | ✅ defined |
| 6 | POST | `/api/cards` | Cashier | ✅ defined |
| 7 | POST | `/api/cards/lookup` | Cashier | ✅ defined |
| 8 | POST | `/api/topups` | Cashier | ✅ defined |
| 9 | POST | `/api/extensions` | Cashier | ✅ defined |
| 10 | POST | `/api/cards/replace` | Cashier | ✅ defined |
| 11 | GET | `/api/tv` | TV | ✅ defined |
| 12 | POST | `/api/login` (+ `/api/logout`, `/api/me`) | Cashier / Admin | ✅ defined |
| 13 | GET / PUT | `/api/settings` | Admin | ✅ defined |
| 14 | GET / POST | `/api/devices` (+ `/update`, `/new-key`) | Admin | ✅ defined |
| 15 | POST | `/api/cards/block` | Admin | ✅ defined |
| 16 | POST | `/api/corrections` | Admin | ✅ defined |
| 17 | GET | `/api/reports/day` | Admin | ✅ defined |
| 18 | PUT | `/api/cards` | Cashier | ✅ defined |
| 19 | POST | `/api/cards/unblock` | Admin | ✅ defined |
| 20 | POST | `/api/zone/close-session` | Cashier / Admin | ✅ defined |

---

## 1. POST `/api/machine/tap`

**Who:** ESP32 next to a machine
**What:** a child taps a card to play one game

**Request**
```
POST /api/machine/tap
X-Device-Key: <machine api_key>
```
```json
{ "card_uid": "04:A1:B2:C3", "request_id": "m3-000127" }
```

**Backend steps**
1. Check `api_key` → unknown: `401`
2. Device is not a machine → `403`
3. `request_id` already used → return the current balance, charge nothing
4. Find the card → not found: `404`
5. Card blocked → `403`
6. Balance < machine price → `402`
7. Add a transaction: `-price`, type `machine`
8. Return `200`

**Responses**
```json
200  { "ok": true,  "balance": 40 }
402  { "ok": false, "error": "not_enough_points", "balance": 5 }
403  { "ok": false, "error": "card_blocked" }
404  { "ok": false, "error": "unknown_card" }
```

**ESP32 after the answer**
- `200` → show OK and start the game
- anything else → show the error, do not start the game

---

## 2. POST `/api/zone/card`

**Who:** Zone tablet (device of kind `zone_door`)
**What:** a parent taps a card; the tablet shows the card and the packages it can buy now.
This endpoint only reads: no `request_id`, no points taken, no session created.

**Request**
```
POST /api/zone/card
X-Device-Key: <zone-door api_key>
```
```json
{ "card_uid": "04:A1:B2:C3" }
```

**Backend steps**
1. Check `api_key` → unknown: `401`
2. Device is not a zone door → `403 not_a_zone_door`
3. `card_uid` empty → `400 bad_request`
4. Card not found → `404 unknown_card`
5. Card blocked → `403 card_blocked`
6. Card already has an `active` session → `200` with `"inside"` (see below);
   a card with a `waiting` session gets `200` with `"waiting"`
7. Hall closed now (before opening or from closing time, settings `hours_mon` … `hours_sun`,
   e.g. `"10:00-20:00"`, local time Africa/Casablanca) → `409 hall_closed`
8. Build the 3 packages with the price for the card type
   (type 1: `zone_1p_1h`, `zone_1p_2h`, `zone_1p_3h` / type 2: `zone_2p_1h`, `zone_2p_2h`, `zone_2p_3h`).
   For each package, in this order:
   - now + package hours is after today's closing time → `allowed: false`, `reason: "after_closing"`
   - balance < price → `allowed: false`, `reason: "not_enough_points"`
   - else → `allowed: true`, `reason: ""`
9. Return `200`

Example: 18:30, the hall closes at 20:00 → 1h allowed (ends 19:30), 2h and 3h `after_closing`.

**Responses**
```json
200 {
  "ok": true,
  "card": { "number": 1, "type": 2, "parent_name": "Ahmed", "children": ["Adam", "Sara"], "balance": 60 },
  "packages": [
    { "package": "1h", "price": 50,  "allowed": true,  "reason": "" },
    { "package": "2h", "price": 90,  "allowed": false, "reason": "not_enough_points" },
    { "package": "3h", "price": 120, "allowed": false, "reason": "not_enough_points" }
  ],
  "zone_full": false,
  "waiting_count": 0
}
400 { "ok": false, "error": "bad_request" }
403 { "ok": false, "error": "not_a_zone_door" }
403 { "ok": false, "error": "card_blocked" }
404 { "ok": false, "error": "unknown_card" }
409 { "ok": false, "error": "hall_closed" }
```
The end of the `200` answer depends on the card:
- **no session:** `"zone_full"` (no room now for all the card's children) and `"waiting_count"` (cards already waiting).
  If either is not empty/false, choosing a package puts the card on the waiting list.
- **waiting session:** instead of those two fields,
  `"waiting": { "position": 1, "your_turn": true, "package": "2h" }`
  (`your_turn` = first in line and enough free places; `package` = the one chosen when it started waiting).
- **active session (children inside):** instead of those two fields,
  `"inside": { "number": 1, "ends_at": "20:23", "children": [ { "name": "Adam", "state": "inside" }, { "name": "Sara", "state": "temp_out" } ] }`
  (every child of the session with its state `inside`, `temp_out` or `out`; `ends_at` is Casablanca time).
  `/api/zone/enter` still answers `409 session_already_open` for this card.

**Tablet after the answer**
- `200` → show the card and the packages; only `allowed: true` packages can be chosen
- `200` with `zone_full: true` or `waiting_count > 0` → warn the parent: they will wait
- `200` with `waiting` → show the position; if `your_turn`, let them enter
- `200` with `inside` → show the children; let the parent choose a short break, coming back or leaving (`/api/zone/exit`)
- anything else → show the error

---

## 3. POST `/api/zone/enter`

**Who:** Zone tablet (device of kind `zone_door`)
**What:** the parent picks a package; the children enter the play zone and the points are taken.
If the zone is full, or other cards are already waiting, the card goes on the **waiting list** instead.

**Waiting list rule (strict order):** the waiting list is the sessions with status `waiting`, oldest first.
A card can enter only if it is **first** in the list **and** there are enough free places for its type
(free places = `zone_capacity` − children `inside` or `temp_out` in `active` sessions; type 1 needs 1, type 2 needs 2).
Nobody can skip the first one. The waiting card's parent taps again when there is room.

**Request**
```
POST /api/zone/enter
X-Device-Key: <zone-door api_key>
```
```json
{ "card_uid": "04:A1:B2:C3", "package": "1h", "request_id": "z-000201" }
```

**Backend steps**
1. Check `api_key` → unknown: `401`
2. Device is not a zone door → `403 not_a_zone_door`
3. `card_uid`, `package` or `request_id` empty → `400 bad_request`
4. `package` is not `1h`, `2h` or `3h` → `400 bad_package`
5. `request_id` already used → `200` with the card's open session and current balance, charge nothing
6. Card not found → `404 unknown_card`
7. Card blocked → `403 card_blocked`
8. Card already has an `active` session → `409 session_already_open`

**A. The card has no session**

9. Hall closed now → `409 hall_closed`
10. The chosen package is not allowed (same rules as endpoint 2):
    - ends after closing time → `409 after_closing`
    - balance < price → `402 not_enough_points`
11. Not its turn (zone full for its type, **or** the waiting list is not empty) →
    create a session with status `waiting` and the chosen package (no times, no children, no points taken)
    → `200 { "status": "waiting", "position": N }`
12. Otherwise → **enter** (see below)

**B. The card already has a `waiting` session**

9. Not first in the list, or not enough free places → `409 not_your_turn` (with its `position`)
10. Use the package saved in the waiting session (the `package` in the request is ignored), and check again:
    hall closed → `409 hall_closed`, ends after closing → `409 after_closing`, balance < price → `402 not_enough_points`.
    The session stays `waiting`.
11. Otherwise → **enter** (see below)

**Enter**
- The session becomes `active` (new row, or the waiting row is updated):
  `started_at` = now, `ends_at` = now + package hours (both UTC, `YYYY-MM-DD HH:MM:SS`)
- One `session_kids` row per child of the card, state `inside`
- Add a transaction: `-price`, type `zone`, made by the zone door, with the `request_id`
- Return `200 { "status": "active", ... }`

Steps 5 to the end run in one SQL transaction.

**Responses**
```json
200 { "ok": true, "status": "active", "session_id": 12, "ends_at": "20:00", "balance": 50 }
200 { "ok": true, "status": "waiting", "position": 2 }
400 { "ok": false, "error": "bad_request" }
400 { "ok": false, "error": "bad_package" }
402 { "ok": false, "error": "not_enough_points", "balance": 5 }
403 { "ok": false, "error": "not_a_zone_door" }
403 { "ok": false, "error": "card_blocked" }
404 { "ok": false, "error": "unknown_card" }
409 { "ok": false, "error": "session_already_open" }
409 { "ok": false, "error": "hall_closed" }
409 { "ok": false, "error": "after_closing" }
409 { "ok": false, "error": "not_your_turn", "position": 2 }
```
`ends_at` is shown as `HH:MM` in Casablanca time.
With a repeated `request_id`, if the session is already finished, `status` is `"finished"`, `session_id` is `0` and `ends_at` is `""`.
Joining the waiting list takes no points, so it writes no ledger row and does not record the `request_id`:
sending the same request again gives `409 not_your_turn` (or enters, if it is now the card's turn).

**Tablet after the answer**
- `200` `active` → show "welcome" and the end time; open the door
- `200` `waiting` → show the position; the door stays closed
- `409 not_your_turn` → show the position; the door stays closed
- anything else → show the error, the door stays closed

---

## 4. POST `/api/zone/exit`

**Who:** Zone tablet (device of kind `zone_door`)
**What:** one or more children go out for a moment, come back, or leave for good.
No money moves: no `request_id`, no transaction in the ledger.

**Request**
```
POST /api/zone/exit
X-Device-Key: <zone-door api_key>
```
```json
{ "card_uid": "04:A1:B2:C3", "children": ["Sara"], "action": "temp" }
```
`action` is one of:
- `temp` — the child goes out for a moment (toilet, food). The timer keeps running.
- `back` — the child comes back in after a `temp`.
- `final` — the child leaves for good.

**Backend steps**
1. Check `api_key` → unknown: `401`
2. Device is not a zone door → `403 not_a_zone_door`
3. `card_uid` empty or `children` empty → `400 bad_request`
4. `action` is not `temp`, `back` or `final` → `400 bad_action`
5. Card not found → `404 unknown_card` (a blocked card **can** still exit)
6. Card has no `active` or `waiting` session → `409 no_open_session`
7. Card has a `waiting` session (on the waiting list, never went in):
   - action `final` → the session is cancelled (status `finished`)
     → `200 { "ok": true, "session_status": "finished", "children": [] }`
   - any other action → `409 no_open_session`
8. A name in `children` is not a child of this session → `400 child_not_in_session`
9. Change each child's state:

   | action | from | to |
   |---|---|---|
   | `temp` | `inside` | `temp_out` |
   | `back` | `temp_out` | `inside` — only before `ends_at`, else `409 time_over` |
   | `final` | `inside` or `temp_out` | `out` |

   Any other change → `409 bad_state` (with the child's name and state).
   If one child fails, nothing is changed.
10. Every child of the session is `out` → session status `finished`
11. Return `200` with **all** the children of the session

Steps 5 to 10 run in one SQL transaction.
When children leave, the waiting list does not move by itself: the next card's parent taps again (endpoint 3).

**Responses**
```json
200 {
  "ok": true,
  "session_status": "active",
  "children": [
    { "name": "Adam", "state": "inside" },
    { "name": "Sara", "state": "temp_out" }
  ]
}
400 { "ok": false, "error": "bad_request" }
400 { "ok": false, "error": "bad_action" }
400 { "ok": false, "error": "child_not_in_session" }
403 { "ok": false, "error": "not_a_zone_door" }
404 { "ok": false, "error": "unknown_card" }
409 { "ok": false, "error": "no_open_session" }
409 { "ok": false, "error": "time_over" }
409 { "ok": false, "error": "bad_state", "child": "Sara", "state": "out" }
```
`session_status` is `"finished"` when the last child went out.

**Tablet after the answer**
- `200` → open the door, show the children's states
- anything else → show the error, the door stays closed

---

## 5. POST `/api/cinema/tap`

**Who:** ESP32 at the cinema door (device of kind `cinema_door`)
**What:** a card is tapped; everyone on the card enters the cinema and the points are taken.
No capacity check for now (a staff member watches the room).

**Request**
```
POST /api/cinema/tap
X-Device-Key: <cinema-door api_key>
```
```json
{ "card_uid": "04:A1:B2:C3", "request_id": "cin-000101" }
```

**Backend steps**
1. Check `api_key` → unknown: `401`
2. Device is not a cinema door → `403 not_a_cinema_door`
3. `card_uid` or `request_id` empty → `400 bad_request`
4. `request_id` already used → `200` with the current balance, charge nothing
5. Card not found → `404 unknown_card`
6. Card blocked → `403 card_blocked`
7. Hall closed now (same opening hours as the zone) → `409 hall_closed`
8. now + `cinema_minutes` (15) is after today's closing time → `409 after_closing`
   (ending exactly at closing time is allowed: closing 20:00 → last entry 19:45)
9. Price = `cinema_price` (15) × persons, where persons = card type
   (type 1 = 1 person = 15, type 2 = 2 persons = 30). One tap lets everyone on the card in.
10. Balance < price → `402 not_enough_points`
11. Add a transaction: `-price`, type `cinema`, made by the cinema door
12. Return `200`

Steps 4 to 11 run in one SQL transaction.

**Responses**
```json
200 { "ok": true, "persons": 2, "price": 30, "balance": 70 }
400 { "ok": false, "error": "bad_request" }
402 { "ok": false, "error": "not_enough_points", "balance": 5 }
403 { "ok": false, "error": "not_a_cinema_door" }
403 { "ok": false, "error": "card_blocked" }
404 { "ok": false, "error": "unknown_card" }
409 { "ok": false, "error": "hall_closed" }
409 { "ok": false, "error": "after_closing" }
```
With a repeated `request_id`, `persons` and `price` are computed again from the card type and today's `cinema_price`.

**ESP32 after the answer**
- `200` → show OK and open the door
- anything else → show the error, the door stays closed

---

## 11. GET `/api/tv`

**Who:** the TV screen (device of kind `tv`)
**What:** shows every child in the play zone with their time left, and the waiting list.
This endpoint only reads. The TV calls it again every few seconds.

**Request**
```
GET /api/tv
X-Device-Key: <tv api_key>
```
No body.

**Backend steps**
1. Check `api_key` → unknown: `401`
2. Device is not a TV → `403 not_a_tv`
3. Read every child with state `inside` or `temp_out` in an `active` session
4. For each child: `remaining` = `ends_at` − now; `minutes_left` = remaining in whole minutes
   (cut toward zero, negative when the time is over), and a color
   (settings `warning_minutes` = 5, `grace_minutes` = 10):

   | condition (in this order) | color |
   |---|---|
   | state `temp_out` | `out` |
   | remaining > `warning_minutes` | `green` |
   | remaining > 0 | `orange` |
   | remaining > −`grace_minutes` | `red` |
   | otherwise | `red_blink` |

   Examples: 20 min left → green, exactly 5 → orange, 0 → red, 9 over → red, 10 over → red_blink.
5. Sort the children: smallest time left first (the most urgent at the top)
6. Waiting list: every `waiting` session in order, with the card number, its position and
   `your_turn` (same rule as endpoint 3: first in line and enough free places — only the first can be `true`)
7. Return `200`

**Responses**
```json
200 {
  "ok": true,
  "now": "19:30",
  "kids": [
    { "card_number": 1, "name": "Adam", "state": "inside",   "ends_at": "20:23", "minutes_left": 53, "color": "green" },
    { "card_number": 1, "name": "Sara", "state": "temp_out", "ends_at": "20:23", "minutes_left": 53, "color": "out" }
  ],
  "waiting": [
    { "card_number": 5, "position": 1, "your_turn": false }
  ]
}
403 { "ok": false, "error": "not_a_tv" }
```
All times are `HH:MM` in Casablanca time.

---

## Cards

Card lifecycle:

```
sell (6) ──► active ──► edit info (18)
               │
               ├──► lost ──► replace (10) ──► old card blocked, new card active
               │
               └──► block (15) ◄──► unblock (19)
```

Lookup (7) can be used at any time.

### 6. POST `/api/cards` — sell a new card

**Who:** Cashier screen, logged-in staff with role `cashier` or `admin` (see Staff auth)

**Request**
```
POST /api/cards
Authorization: Bearer <token>
```
```json
{
  "card_uid": "04:A1:B2:C3",
  "number": 37,
  "type": 2,
  "parent_name": "Ahmed",
  "parent_phone": "0612345678",
  "children": ["Adam", "Sara"],
  "request_id": "c-000501"
}
```
`parent_phone` is optional.

**Cleaning (before any check)**
- `parent_name` and each child name: spaces at the start and end are removed (`"  Ali  "` → `"Ali"`).
- `parent_phone`: every space is removed (`"06 12 34 56 78"` → `"0612345678"`).

**Backend steps**
1. Token missing, unknown or expired → `401 unauthorized`
2. Role is not `cashier` or `admin` → `403 forbidden`
3. `card_uid`, `parent_name` or `request_id` empty → `400 bad_request`
4. `type` is not 1 or 2 → `400 bad_type`
5. Number of children ≠ `type` (type 1 = 1 child, type 2 = 2 children) → `400 children_do_not_match_type`
6. A child name is empty → `400 empty_child_name`
7. `request_id` already used:
   - by the `card_sale` of a card with the **same** `card_uid` → this is a retry (the first answer was lost):
     return `200` with the same answer as the first time, add nothing
   - by anything else → `409 request_id_already_used`
8. `card_uid` already exists → `409 card_already_exists`
9. `number` already used by another card (blocked cards included) → `409 number_already_used`
10. Create the row in `cards` (status `active`) and 1 or 2 rows in `children`
11. Add a transaction: type `card_sale`, 0 points, `money_mad` = `card_price` from settings (20), with `user_id` = the logged-in staff member
12. Return `200` with `card_price` (MAD, from settings): the money the cashier collects

Steps 7 to 11 run in one SQL transaction. `number` is UNIQUE in the `cards` table.

**Responses**
```json
200  { "ok": true, "card_id": 4, "number": 37, "balance": 0, "card_price": 20 }
400  { "ok": false, "error": "bad_request" }
400  { "ok": false, "error": "bad_type" }
400  { "ok": false, "error": "children_do_not_match_type" }
400  { "ok": false, "error": "empty_child_name" }
401  { "ok": false, "error": "unauthorized" }
403  { "ok": false, "error": "forbidden" }
409  { "ok": false, "error": "card_already_exists" }
409  { "ok": false, "error": "number_already_used" }
409  { "ok": false, "error": "request_id_already_used" }
```

### 7. POST `/api/cards/lookup` — find a card

**Who:** Cashier screen, logged-in staff with role `cashier` or `admin` (see Staff auth)

**Request** (one of the two)
```
POST /api/cards/lookup
Authorization: Bearer <token>
```
```json
{ "card_uid": "04:A1:B2:C3" }
{ "phone": "0612345678" }
```
Search by phone is used when the card is lost. Spaces in `phone` are removed before searching.
This endpoint only reads: no `request_id`, nothing is written.

**Backend steps**
1. Token missing, unknown or expired → `401 unauthorized`
2. Role is not `cashier` or `admin` → `403 forbidden`
3. `card_uid` and `phone` both empty → `400 bad_request`
4. Search by `card_uid` if given, otherwise by `parent_phone`. Blocked cards are included.
   A phone can match several cards.
5. Nothing found → `404 unknown_card`
6. Return `200` with every card found

**Responses**
```json
200 {
  "ok": true,
  "cards": [
    {
      "number": 37,
      "uid": "04:A1:B2:C3",
      "type": 2,
      "status": "active",
      "parent_name": "Ahmed",
      "parent_phone": "0612345678",
      "children": ["Adam", "Sara"],
      "balance": 40,
      "first_topup_done": true,
      "last_transactions": [
        { "points": 20, "money_mad": 20, "type": "topup", "device_name": "", "staff_name": "admin", "created_at": "2026-12-10 18:40:02", "time": "10/12/2026 18:40" },
        { "points": -10, "money_mad": 0, "type": "machine", "device_name": "machine-1", "staff_name": "", "created_at": "2026-12-10 18:37:50", "time": "10/12/2026 18:37" }
      ]
    }
  ]
}
400 { "ok": false, "error": "bad_request" }
401 { "ok": false, "error": "unauthorized" }
403 { "ok": false, "error": "forbidden" }
404 { "ok": false, "error": "unknown_card" }
```
- `parent_phone` is `null` when no phone was given.
- `balance` = sum of all the card's ledger points.
- `first_topup_done` = the card has at least one `topup` row.
- `created_at` is UTC; `time` is the same moment as `DD/MM/YYYY HH:MM` in Casablanca time. Pages show `time` as it is
  (a browser can have older time zone data than the server).
- `last_transactions` = the last 10 ledger rows, newest first. Each row says who made it: `device_name` (e.g. `machine-1`, `zone-door`) **or** `staff_name`
  (the staff username, e.g. `admin`, for card sale, top-up, bonus, extension, transfer). The other one is `""`.

### 8. POST `/api/topups` — top up a card

**Who:** Cashier screen, logged-in staff with role `cashier` or `admin` (see Staff auth)

**Request**
```
POST /api/topups
Authorization: Bearer <token>
```
```json
{ "card_uid": "04:A1:B2:C3", "amount_mad": 100, "request_id": "t-000301" }
```
1 MAD paid = 1 point.

**Backend steps**
1. Token missing, unknown or expired → `401 unauthorized`
2. Role is not `cashier` or `admin` → `403 forbidden`
3. `card_uid` or `request_id` empty → `400 bad_request`
4. `amount_mad` < `min_topup` from settings (10) → `400 amount_too_small`
5. `request_id` already used (a retry) → return the current balance and the **original** `bonus`
   (the points of the row `request_id` + `"-bonus"`, 0 if none), add nothing
6. Card not found → `404 unknown_card`
7. Card blocked → `403 card_blocked`
8. Check if this is the card's **first** top-up (no `topup` row yet)
9. Add a transaction: type `topup`, `points` = `amount_mad`, `money_mad` = `amount_mad`
10. First top-up only: add the bonus (see below) as a second transaction:
    type `bonus`, `points` = bonus, `money_mad` = 0, `request_id` = request_id + `"-bonus"`
11. Return `200` with the new balance

Steps 4 to 10 run in one SQL transaction. Both rows carry `user_id` = the logged-in staff member.

**First top-up bonus** (settings `bonus_min_1`, `bonus_pct_1`, `bonus_min_2`, `bonus_pct_2`)
- amount ≥ `bonus_min_2` (100) → `bonus_pct_2` (10 %)
- else amount ≥ `bonus_min_1` (50) → `bonus_pct_1` (5 %)
- else no bonus
- bonus = amount × pct / 100, fraction dropped

Examples: first top-up 100 → bonus 10, balance 110. First top-up 70 → 3.5 → bonus 3, balance 73.
Second top-up 100 → bonus 0.

**Responses**
```json
200  { "ok": true, "balance": 110, "bonus": 10, "time": "10/12/2026 18:40" }
400  { "ok": false, "error": "bad_request" }
400  { "ok": false, "error": "amount_too_small" }
401  { "ok": false, "error": "unauthorized" }
403  { "ok": false, "error": "forbidden" }
403  { "ok": false, "error": "card_blocked" }
404  { "ok": false, "error": "unknown_card" }
```

### 9. POST `/api/extensions` — add one hour to a zone session

**Who:** Cashier screen, logged-in staff with role `cashier` or `admin` (see Staff auth)

**Request**
```
POST /api/extensions
Authorization: Bearer <token>
```
```json
{ "card_uid": "04:A1:B2:C3", "request_id": "ext-000401" }
```

**Backend steps**
1. Token missing, unknown or expired → `401 unauthorized`
2. Role is not `cashier` or `admin` → `403 forbidden`
3. `card_uid` or `request_id` empty → `400 bad_request`
4. `request_id` already used → `200` with the session's current `ends_at` and balance, charge nothing
5. Card not found → `404 unknown_card`
6. Card blocked → `403 card_blocked`
7. Card has no `active` session (a `waiting` session does not count) → `409 no_open_session`
8. Hall closed now → `409 hall_closed`
9. New end = **current `ends_at` + 1 hour** (not now + 1 hour).
   New end after today's closing time → `409 after_closing`
10. Price = the 1h package for the card type (`zone_1p_1h` = 30 or `zone_2p_1h` = 50)
11. Balance < price → `402 not_enough_points`
12. The session's `ends_at` = new end (UTC, `YYYY-MM-DD HH:MM:SS`)
13. Add a transaction: `-price`, type `extension`, with `user_id` = the logged-in staff member
14. Return `200`

Steps 4 to 13 run in one SQL transaction.

Examples (closing 20:00): ends 18:00 → new end 19:00. Ends 19:30 → `after_closing`.
Time already over (ended 18:55, now 19:00) → new end 19:55: the late minutes are not given back.

**Responses**
```json
200 { "ok": true, "ends_at": "21:23", "price": 50, "balance": 0 }
400 { "ok": false, "error": "bad_request" }
402 { "ok": false, "error": "not_enough_points", "balance": 0 }
401 { "ok": false, "error": "unauthorized" }
403 { "ok": false, "error": "forbidden" }
403 { "ok": false, "error": "card_blocked" }
404 { "ok": false, "error": "unknown_card" }
409 { "ok": false, "error": "no_open_session" }
409 { "ok": false, "error": "hall_closed" }
409 { "ok": false, "error": "after_closing" }
```
`ends_at` is shown as `HH:MM` in Casablanca time.
With a repeated `request_id`, `price` is computed again from today's settings; if the session is already finished, `ends_at` is `""`.

### 18. PUT `/api/cards` — edit card info

**Who:** Cashier

**Request**
```json
{ "card_uid": "04:A1:B2:C3", "parent_phone": "0698765432", "children": ["Adam", "Sarah"] }
```

**Rules**
- Only the fields sent are changed.
- `type` and balance can **not** be changed here.

**Response**
```json
200 { "ok": true }
```

### 10. POST `/api/cards/replace` — replace a lost card

**Who:** Cashier screen, logged-in staff with role `cashier` or `admin` (see Staff auth)

**Request**
```
POST /api/cards/replace
Authorization: Bearer <token>
```
```json
{ "old_number": 37, "new_card_uid": "09:FF:12:7A", "new_number": 52, "request_id": "rep-000502" }
```
Uses the old card's **number**, because the old card is not in the customer's hand.
**Decision:** the new card gets a **new printed number** (`number` is UNIQUE in `cards`).

**Backend steps**
1. Token missing, unknown or expired → `401 unauthorized`
2. Role is not `cashier` or `admin` → `403 forbidden`
3. `new_card_uid` or `request_id` empty, or `old_number` / `new_number` ≤ 0 → `400 bad_request`
4. `request_id` already used → `409 request_id_already_used`
5. Old card (by number) not found → `404 unknown_card` (an old card that is already blocked is allowed)
6. Old card has a `waiting` or `active` zone session → `409 session_open`
7. `new_card_uid` already exists → `409 card_already_exists`
8. `new_number` already used → `409 number_already_used`
9. Old card → `blocked`
10. New card (`active`): same type, `parent_name`, `parent_phone`, and the same children names
11. Move the points, only if the old balance > 0:
    - old card: `-balance`, type `transfer`, `request_id`
    - new card: `+balance`, type `transfer`, `request_id` + `"-in"`
12. Card sale on the new card: 0 points, `money_mad` = `card_price` (20), type `card_sale`, `request_id` + `"-sale"`
13. Return `200` with `card_price`: the money the cashier collects for the new card

All ledger rows carry `user_id` = the logged-in staff member (`device_id` is empty). Steps 4 to 12 run in one SQL transaction.

**Responses**
```json
200 { "ok": true, "old_number": 37, "new_number": 52, "balance": 40, "card_price": 20 }
400 { "ok": false, "error": "bad_request" }
401 { "ok": false, "error": "unauthorized" }
403 { "ok": false, "error": "forbidden" }
404 { "ok": false, "error": "unknown_card" }
409 { "ok": false, "error": "request_id_already_used" }
409 { "ok": false, "error": "session_open" }
409 { "ok": false, "error": "card_already_exists" }
409 { "ok": false, "error": "number_already_used" }
```
`balance` is the new card's balance (the old card's balance, moved).

### 15. POST `/api/cards/block` — block a card

**Who:** logged-in staff with role `admin` only (`Authorization: Bearer <token>`)

**Request**
```json
{ "number": 37 }
```
Uses the printed card **number** (read on the card or the TV), not the uid.

**Backend steps**
1. Token missing, unknown or expired → `401 unauthorized`
2. Role is not `admin` → `403 forbidden`
3. `number` ≤ 0 → `400 bad_request`
4. Card not found → `404 unknown_card`
5. Already blocked → `200`, nothing to do
6. Status → `blocked`. The points stay on the card. Nothing is written to the ledger.
   A blocked card that is in the zone can still exit (endpoint 4).

**Responses**
```json
200 { "ok": true, "number": 37, "status": "blocked" }
400 { "ok": false, "error": "bad_request" }
401 { "ok": false, "error": "unauthorized" }
403 { "ok": false, "error": "forbidden" }
404 { "ok": false, "error": "unknown_card" }
```

### 19. POST `/api/cards/unblock` — unblock a card

**Who:** logged-in staff with role `admin` only (`Authorization: Bearer <token>`)

**Request**
```json
{ "number": 37 }
```

**Backend steps:** the same as block (15), the other way: already active → `200`, nothing to do;
else status → `active`. The points work again. Nothing is written to the ledger.

**Responses**
```json
200 { "ok": true, "number": 37, "status": "active" }
400 { "ok": false, "error": "bad_request" }
401 { "ok": false, "error": "unauthorized" }
403 { "ok": false, "error": "forbidden" }
404 { "ok": false, "error": "unknown_card" }
```

### 20. POST `/api/zone/close-session` — close a zone session by hand

**Who:** logged-in staff with role `cashier` or `admin` (`Authorization: Bearer <token>`)
**What:** a child left without tapping out, or a parent left the waiting list.

**Request**
```json
{ "number": 1 }
```
Uses the printed card **number** (read on the TV), not the uid.

**Backend steps**
1. Token missing, unknown or expired → `401 unauthorized`
2. Role is not `cashier` or `admin` → `403 forbidden`
3. `number` ≤ 0 → `400 bad_request`
4. Card not found → `404 unknown_card`
5. No `waiting` or `active` session → `409 no_open_session`
6. Every child of the session → `out`, the session → `finished`
7. No refund, nothing written to the ledger
8. Return `200` with the status the session had (`active` or `waiting`)

Steps 4 to 6 run in one SQL transaction.

**Responses**
```json
200 { "ok": true, "number": 1, "closed": "active" }
400 { "ok": false, "error": "bad_request" }
401 { "ok": false, "error": "unauthorized" }
403 { "ok": false, "error": "forbidden" }
404 { "ok": false, "error": "unknown_card" }
409 { "ok": false, "error": "no_open_session" }
```

---

## Staff

### 12. POST `/api/login` — staff login

**Who:** a staff page (cashier or admin). No `X-Device-Key`, no token: this is where the token comes from.

**Request**
```json
{ "username": "admin", "password": "..." }
```

**Backend steps**
1. `username` or `password` empty → `400 bad_request`
2. Unknown user **or** wrong password → `401 bad_credentials`
   (the same answer, and about the same time, for both: nobody can guess usernames)
3. Create a token (32 random bytes, hex), valid 12 hours
4. Return `200`

**Responses**
```json
200 { "ok": true, "token": "3f9a…(64 hex)", "username": "admin", "role": "admin", "expires_at": "08:09" }
400 { "ok": false, "error": "bad_request" }
401 { "ok": false, "error": "bad_credentials" }
```
`expires_at` is `HH:MM` in Casablanca time.

### POST `/api/logout` — end the session

**Who:** a logged-in staff member (`Authorization: Bearer <token>`). No body.
The token is removed: using it again gives `401 unauthorized`.

```json
200 { "ok": true }
401 { "ok": false, "error": "unauthorized" }
```

### GET `/api/me` — who am I?

**Who:** a logged-in staff member (`Authorization: Bearer <token>`). No body.
Used to check a token (like `GET /api/device/me` for devices).

```json
200 { "ok": true, "username": "admin", "role": "admin" }
401 { "ok": false, "error": "unauthorized" }
```

---

## Users

Staff accounts. **Password rule** (everywhere): at least **8 characters** (and at most 72 bytes, the bcrypt limit).
No answer ever contains a password or a hash, and they are never written to the logs.

### POST `/api/users` — create a staff user

**Who:** role `admin` only (`Authorization: Bearer <token>`)

**Request**
```json
{ "username": "karim", "password": "...", "role": "cashier" }
```

**Backend steps**
1. Token missing, unknown or expired → `401 unauthorized`; role is not `admin` → `403 forbidden`
2. `username` empty (spaces at the start and end are removed first), or password breaks the rule → `400 bad_request`
3. `role` is not `cashier` or `admin` → `400 bad_role`
4. `username` already exists → `409 username_taken`
5. Save the user with the bcrypt hash of the password → `200`

**Responses**
```json
200 { "ok": true, "id": 2, "username": "karim", "role": "cashier" }
400 { "ok": false, "error": "bad_request" }
400 { "ok": false, "error": "bad_role" }
409 { "ok": false, "error": "username_taken" }
```

### GET `/api/users` — list the staff users

**Who:** role `admin` only. No body.

```json
200 { "ok": true, "users": [ { "id": 1, "username": "admin", "role": "admin" }, { "id": 2, "username": "karim", "role": "cashier" } ] }
```

### POST `/api/users/password` — reset another user's password

**Who:** role `admin` only

**Request**
```json
{ "username": "karim", "new_password": "..." }
```

**Backend steps**
1. User not found → `404 unknown_user`
2. New password breaks the rule → `400 bad_request`
3. Save the new hash, then remove **all** that user's tokens: they must log in again → `200`

**Responses**
```json
200 { "ok": true }
400 { "ok": false, "error": "bad_request" }
404 { "ok": false, "error": "unknown_user" }
```

### POST `/api/me/password` — change my own password

**Who:** any logged-in staff (`Authorization: Bearer <token>`), any role

**Request**
```json
{ "old_password": "...", "new_password": "..." }
```

**Backend steps**
1. Old password wrong → `401 bad_credentials`
2. New password breaks the rule → `400 bad_request`
3. Save the new hash, then remove **all** my tokens (this one too): log in again with the new password → `200`

**Responses**
```json
200 { "ok": true }
400 { "ok": false, "error": "bad_request" }
401 { "ok": false, "error": "bad_credentials" }
```

---

## Settings and devices

All routes here: role `admin` only (`Authorization: Bearer <token>`).
Missing token → `401 unauthorized`, other role → `403 forbidden`.

### 13. GET `/api/settings` — read the settings

```json
200 { "ok": true, "settings": { "card_price": "20", "zone_1p_1h": "30", "hours_fri": "14:00-20:00", "...": "..." } }
```
All values are text.

### 13. PUT `/api/settings` — change settings

**Request:** one or more keys, values as **text**:
```json
{ "zone_1p_1h": "35", "hours_fri": "14:00-21:00" }
```

**Backend steps**
1. Empty body → `400 bad_request`
2. For each key (in alphabetical order):
   - not already in the settings table → `400 unknown_setting` (with the `key`)
   - `hours_...` keys: `"HH:MM-HH:MM"`, two valid times, opening before closing → else `400 bad_value`
   - every other key: a whole number ≥ 0 → else `400 bad_value` (with the `key`)
3. All keys are saved in **one transaction**: if one is bad, nothing is saved
4. Return `200` with all the settings (same as GET)

A new value is used at once by the next request (prices, hours, capacity…).

**Responses**
```json
200 { "ok": true, "settings": { "...": "..." } }
400 { "ok": false, "error": "bad_request" }
400 { "ok": false, "error": "unknown_setting", "key": "foo" }
400 { "ok": false, "error": "bad_value", "key": "zone_1p_1h" }
```

### 14. GET `/api/devices` — list the devices

The `api_key` is **never** shown here.
```json
200 { "ok": true, "devices": [ { "id": 1, "name": "machine-1", "kind": "machine", "price": 10, "active": true } ] }
```
`price` is `null` for devices without a price (doors, cashier, tv).

### 14. POST `/api/devices` — add a device

**Request**
```json
{ "name": "machine-9", "kind": "machine", "price": 10 }
```

**Backend steps**
1. `name` empty → `400 bad_request`
2. `kind` not `machine`, `zone_door`, `cinema_door`, `cashier` or `tv` → `400 bad_kind`
3. `kind` is `machine` and `price` missing or ≤ 0 → `400 bad_price`
4. `name` already used → `409 name_taken`
5. `api_key` = 32 random bytes (crypto/rand), as hex. The device is `active`.
6. Return `200` — **the only time the key is shown**: write it into the device now.

**Responses**
```json
200 { "ok": true, "id": 13, "name": "machine-9", "api_key": "3f9a…(64 hex)" }
400 { "ok": false, "error": "bad_request" }
400 { "ok": false, "error": "bad_kind" }
400 { "ok": false, "error": "bad_price" }
409 { "ok": false, "error": "name_taken" }
```

### 14. POST `/api/devices/update` — change price or active

**Request** (`price` and `active` are optional; what is not sent stays the same)
```json
{ "name": "machine-3", "price": 15, "active": false }
```

**Backend steps**
1. Device not found → `404 unknown_device`
2. A machine with a price ≤ 0 → `400 bad_price`
3. Save. `active: false` → the device's key stops working at once (`401` on its next request).
4. Return `200` with the device (no key)

**Responses**
```json
200 { "ok": true, "id": 3, "name": "machine-3", "kind": "machine", "price": 15, "active": false }
400 { "ok": false, "error": "bad_price" }
404 { "ok": false, "error": "unknown_device" }
```

### 14. POST `/api/devices/new-key` — give a device a new key

**Request**
```json
{ "name": "machine-3" }
```
A new random `api_key`; the old one stops working at once. Use it when a key was lost or seen by someone.

**Responses**
```json
200 { "ok": true, "name": "machine-3", "api_key": "8c1d…(64 hex)" }
404 { "ok": false, "error": "unknown_device" }
```

---

## Corrections and reports

Admin only (`Authorization: Bearer <admin token>`). A cashier gets `403 forbidden`.

### 16. POST `/api/corrections` — fix a card's points or money

**Request** (`money_mad` is optional, default 0; negative = money given back to the customer)
```json
{ "number": 1, "points": -90, "money_mad": -90, "request_id": "fix-1" }
```

**Backend steps** (one transaction)
1. `number` ≤ 0, `request_id` empty, or `points` and `money_mad` both 0 → `400 bad_request`
2. `request_id` already in the ledger → `409 request_id_already_used`
3. Card not found → `404 unknown_card` (a **blocked** card can be corrected)
4. balance + points < 0 → `409 negative_balance` with the current balance
5. Insert a ledger row: type `correction`, `points`, `money_mad`, `user_id` = admin, `device_id` NULL
6. Return `200` with the new balance

There is no note column, so the reason for the correction is not saved.

**Responses**
```json
200 { "ok": true, "number": 1, "balance": 10 }
400 { "ok": false, "error": "bad_request" }
404 { "ok": false, "error": "unknown_card" }
409 { "ok": false, "error": "request_id_already_used" }
409 { "ok": false, "error": "negative_balance", "balance": 10 }
```

### 17. GET `/api/reports/day?date=2026-12-10` — the daily report

`date` is optional (default: today in Casablanca time). The day is 00:00 → 24:00 **Casablanca time**; the backend turns it into a UTC range to read `ledger.created_at`.

**Fields**
- `money_total`: sum of `money_mad` of all rows of the day
- `money_by_type`: money per ledger type (only types with money)
- `points_spent`: points used by `machine`, `zone`, `cinema`, `extension`, as positive numbers (only types with rows)
- `bonus_given`: bonus points given
- `by_staff`: money and rows per staff user (rows made by a device are not in it)
- `rows`: number of ledger rows of the day

**Responses**
```json
200 { "ok": true, "date": "2026-12-10",
      "money_total": 30,
      "money_by_type": { "card_sale": 20, "topup": 100, "correction": -90 },
      "points_spent": { "machine": 10 },
      "bonus_given": 10,
      "by_staff": [ { "username": "admin", "money": 30, "rows": 5 } ],
      "rows": 9 }
400 { "ok": false, "error": "bad_date" }
```

---

## Background job (no endpoint)

Once a minute the server checks today's opening hours (Casablanca time):

- **Auto-close**: when the hall is closed, every `active` or `waiting` zone session becomes `finished` and all its kids go `out`. One transaction. No refund, no ledger row. The log says how many sessions were closed.
- **Daily backup**: from today's closing time on, if `panda-YYYY-MM-DD.db` (Casablanca date) does not exist yet, the server runs `VACUUM INTO` to make it. The folder is `PANDA_BACKUP_DIR` (default `backups`, created if missing). Only the 30 newest backups are kept. The log shows the file name.
  - Not made between midnight and opening: that file would carry the new date and hide that evening's backup.
  - If the server is off at closing time and starts after midnight, that day has no backup.

---

## Template (copy for each new endpoint)

```
## N. METHOD `/api/...`

**Who:**
**What:**

**Request**
(headers + JSON body)

**Backend steps**
1.

**Responses**
(each status code + JSON)

**After the answer**
```