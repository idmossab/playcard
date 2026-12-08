# Panda Land — Final MVP

## 1. Goal

One NFC card system for the whole hall: the play zone, the cinema room, and 8 arcade machines.
**1 point = 1 MAD.**

## 2. Prices

| Item | Card 1 (1 person) | Card 2 (2 persons) |
|---|---|---|
| Zone 1 hour | 30 | 50 |
| Zone 2 hours | 50 | 90 |
| Zone 3 hours | 70 | 120 |
| Cinema (15 minutes) | 15 | 30 |
| 7 machines | 10 per game | 10 per game |
| 1 machine | 15 per game | 15 per game |

- **Card price:** 20 MAD, paid separately at the cashier.
- **Minimum top-up:** 10 MAD.
- **Extra hour:** normal price, no discount, bought at the cashier.
- All prices can be changed by the admin.

## 3. The card

- **Two types:**
  - **Card 1:** one person.
  - **Card 2:** two persons, always charged the 2-person price.
- The admin chooses the type when selling the card.
- Each card stores: card number, parent name, child name (or both children's names).
- **Lost card:** the old card is blocked and the points move to a new card (20 MAD).
- **A blocked card** is refused everywhere.
- **Points never expire.**

## 4. Cashier

- Sells cards, tops up, and sells extra hours.
- **First top-up bonus** (only once per card):
  - 50 to 99 MAD: **+5%**
  - 100 MAD or more: **+10%**
  - Under 50: no bonus
- The bonus applies to the top-up only, not to the card price.
- Points are always whole numbers; fractions are dropped (e.g. 50 → 52, 70 → 73, 100 → 110).
- **Receipt:** card number, amount topped up, remaining points.

## 5. Zone entry (tablet)

1. The parent taps the card.
2. The parent picks a package; the points are deducted **with no confirmation step**.
3. The door opens.

- **Not enough points:** the screen shows "Top up at the cashier" and the door stays closed.
- **The card already has an active session:** a second tap deducts nothing.
- **Zone is full:** the child joins the waiting list in tap order; no points are deducted until their turn.
- **Card 2 takes two places** and both wait together.
- The zone **capacity** is set by the admin.

## 6. Zone exit (tablet)

1. The parent taps the card.
2. If it is Card 2: **who is leaving?** (first child, second child, or both).
3. **Temporary exit** or **final exit**?
   - **Temporary** (toilet, food): the timer keeps running, the status turns ⚪ "Out", and the child can come back before the time ends without paying again.
   - **Final:** the session closes and the remaining time is lost.

- The timer **never pauses** once the package is paid.
- The **exit button** stays for safety (fire) and is mounted high so children can't reach it.

## 7. Screen (TV + tablet)

- Shows **card number + child name** + remaining time.
- Colors:
  - 🟢 Playing
  - 🟠 5 minutes left
  - 🔴 Time is over
  - 🔴 Flashing: the 10-minute grace period has passed
  - ⚪ Temporarily out
- **10-minute grace period**, no overtime charge.

## 8. Cinema

- **One tap** deducts according to the card type:
  - Card 1: deducts **15**, one person enters.
  - Card 2: deducts **30**, **both enter together**.
- 15 MAD per person = **15 minutes**.
- A staff member watches the time; after 15 minutes they leave.
- The cinema **capacity** is set by the admin.

## 9. Machines

- **8 readers**, one next to each machine.
- **One tap = one game**: points are deducted, a coin pulse is sent to the machine, and the game ends on its own.
- The small screen shows: OK / Not enough points / Blocked.
- Each machine's price and number of pulses are set in the settings.

## 10. Opening hours

- The admin sets the opening and closing time **for each day**.
- Machines work until closing time.
- At closing time, everything closes.
- **Zone and cinema entry:** if the chosen package would end **after closing time**, it is refused and the door stays closed. Example: someone arrives at 18:45 and the hall closes at 19:00 → the 1-hour package is refused.

## 11. Administration

- **admin:** full access (prices, capacity, grace period, bonus, opening hours, blocking cards, corrections, closing the day).
- **cashier:** sells cards, tops up, and sells extra hours.

## 12. Wi-Fi or PC down

Everything stops, the screens show **"Out of service"**, and the doors open with the exit button.