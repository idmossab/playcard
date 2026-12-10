-- Dev-only test cards. Apply by hand: sqlite3 backend/panda.db < backend/db/seed_dev.sql
PRAGMA foreign_keys = ON;
BEGIN;

INSERT INTO cards (uid, number, type, status, parent_name) VALUES
    ('04:A1:B2:C3', 1, 2, 'active',  'Ahmed'),
    ('05:B2:C3:D4', 2, 1, 'active',  'Fatima'),
    ('06:C3:D4:E5', 3, 1, 'blocked', 'Karim');

INSERT INTO children (card_id, name) VALUES
    ((SELECT id FROM cards WHERE uid = '04:A1:B2:C3'), 'Adam'),
    ((SELECT id FROM cards WHERE uid = '04:A1:B2:C3'), 'Sara'),
    ((SELECT id FROM cards WHERE uid = '05:B2:C3:D4'), 'Yassine'),
    ((SELECT id FROM cards WHERE uid = '06:C3:D4:E5'), 'Nour');

INSERT INTO ledger (card_id, points, type, device_id) VALUES
    ((SELECT id FROM cards WHERE uid = '04:A1:B2:C3'), 100, 'topup', (SELECT id FROM devices WHERE name = 'cashier')),
    ((SELECT id FROM cards WHERE uid = '05:B2:C3:D4'),   5, 'topup', (SELECT id FROM devices WHERE name = 'cashier')),
    ((SELECT id FROM cards WHERE uid = '06:C3:D4:E5'),  50, 'topup', (SELECT id FROM devices WHERE name = 'cashier'));

COMMIT;
