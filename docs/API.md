# Panda Land — API

All devices talk to the backend over **HTTP + JSON** on the local Wi-Fi.

- Base URL: `http://<PC-IP>:8000`
- Devices (ESP32, tablet, TV) send their key in the header: `X-Device-Key: <api_key>`
- Staff pages (cashier, admin) send a login token: `Authorization: Bearer <token>`
- Card UIDs and passwords are always sent in the **body**, never in the URL.
- Every request that changes points must include a unique `request_id`
  (if the same `request_id` arrives twice, the backend returns the first answer and does not charge again).
- Cards are **never deleted**, only blocked.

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
| 2 | POST | `/api/zone/card` | Zone tablet | ⏳ |
| 3 | POST | `/api/zone/enter` | Zone tablet | ⏳ |
| 4 | POST | `/api/zone/exit` | Zone tablet | ⏳ |
| 5 | POST | `/api/cinema/tap` | ESP32 (cinema door) | ⏳ |
| 6 | POST | `/api/cards` | Cashier | ✅ defined |
| 7 | POST | `/api/cards/lookup` | Cashier | ✅ defined |
| 8 | POST | `/api/topups` | Cashier | ⏳ |
| 9 | POST | `/api/extensions` | Cashier | ⏳ |
| 10 | POST | `/api/cards/replace` | Cashier | ✅ defined |
| 11 | GET | `/api/tv` | TV | ⏳ |
| 12 | POST | `/api/login` | Cashier / Admin | ⏳ |
| 13 | GET / PUT | `/api/settings` | Admin | ⏳ |
| 14 | GET / POST | `/api/devices` | Admin | ⏳ |
| 15 | POST | `/api/cards/block` | Admin | ✅ defined |
| 16 | POST | `/api/corrections` | Admin | ⏳ |
| 17 | GET | `/api/reports/day` | Admin | ⏳ |
| 18 | PUT | `/api/cards` | Cashier | ✅ defined |
| 19 | POST | `/api/cards/unblock` | Admin | ✅ defined |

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

**Who:** Cashier

**Request**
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

**Backend steps**
1. `card_uid` already exists → `409`
2. `type` 1 with 2 children, or `type` 2 with 1 child → `400`
3. Create the row in `cards` and 1 or 2 rows in `children`
4. Add a transaction: type `card_sale`, 0 points, `money_mad` = card price (20)

**Responses**
```json
200  { "ok": true, "card_id": 37, "balance": 0 }
400  { "ok": false, "error": "children_do_not_match_type" }
409  { "ok": false, "error": "card_already_exists" }
```

### 7. POST `/api/cards/lookup` — find a card

**Who:** Cashier

**Request** (one of the two)
```json
{ "card_uid": "04:A1:B2:C3" }
{ "phone": "0612345678" }
```
Search by phone is used when the card is lost.

**Response**
```json
200 {
  "number": 37, "type": 2, "status": "active",
  "parent_name": "Ahmed", "parent_phone": "0612345678",
  "children": ["Adam", "Sara"],
  "balance": 40,
  "first_topup_done": true,
  "last_transactions": [ "... last 10 transactions ..." ]
}
404 { "ok": false, "error": "unknown_card" }
```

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

**Who:** Cashier

**Request**
```json
{ "old_number": 37, "new_card_uid": "09:FF:12:7A", "request_id": "c-000502" }
```
Uses the card **number**, because the old card is not in the customer's hand.

**Backend steps**
1. Old card → `blocked`
2. New card gets the same parent and children
3. Transactions: `-balance` on the old card and `+balance` on the new card (type `transfer`),
   plus `card_sale` with `money_mad` = card price (20)

**Response**
```json
200 { "ok": true, "balance": 40 }
```

> **Open question:** does the new card keep the **same number** (37) or get a **new number**?
> Same number → `number` is not UNIQUE in `cards`.

### 15. POST `/api/cards/block` — block a card

**Who:** Admin only

**Request**
```json
{ "number": 37, "reason": "stolen" }
```

**Rules:** status → `blocked`. Points stay on the card.

**Response**
```json
200 { "ok": true }
```

### 19. POST `/api/cards/unblock` — unblock a card

**Who:** Admin only

**Request**
```json
{ "number": 37 }
```

**Rules:** status → `active`. The points work again.

**Response**
```json
200 { "ok": true }
```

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