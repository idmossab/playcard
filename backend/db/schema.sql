PRAGMA foreign_keys = ON;

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT    NOT NULL UNIQUE,
    password_hash TEXT    NOT NULL,
    role          TEXT    NOT NULL CHECK (role IN ('admin', 'cashier'))
);

CREATE TABLE devices (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    name    TEXT    NOT NULL UNIQUE,
    kind    TEXT    NOT NULL CHECK (kind IN ('machine', 'zone_door', 'cinema_door', 'cashier', 'tv')),
    price   INTEGER,
    api_key TEXT    NOT NULL UNIQUE,
    active  INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0, 1))
);

CREATE TABLE cards (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    uid          TEXT    NOT NULL UNIQUE,
    number       INTEGER NOT NULL UNIQUE,
    type         INTEGER NOT NULL CHECK (type IN (1, 2)),
    status       TEXT    NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'blocked')),
    parent_name  TEXT    NOT NULL,
    parent_phone TEXT,
    created_at   TEXT    NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE children (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    card_id INTEGER NOT NULL REFERENCES cards(id),
    name    TEXT    NOT NULL
);

CREATE TABLE sessions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    card_id    INTEGER NOT NULL REFERENCES cards(id),
    package    TEXT    NOT NULL CHECK (package IN ('1h', '2h', '3h')),
    status     TEXT    NOT NULL CHECK (status IN ('waiting', 'active', 'finished')),
    started_at TEXT,
    ends_at    TEXT
);

CREATE TABLE session_kids (
    session_id INTEGER NOT NULL REFERENCES sessions(id),
    child_id   INTEGER NOT NULL REFERENCES children(id),
    state      TEXT    NOT NULL DEFAULT 'inside' CHECK (state IN ('inside', 'temp_out', 'out')),
    PRIMARY KEY (session_id, child_id)
);

CREATE TABLE ledger (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    card_id    INTEGER NOT NULL REFERENCES cards(id),
    points     INTEGER NOT NULL,
    money_mad  INTEGER NOT NULL DEFAULT 0,
    type       TEXT    NOT NULL CHECK (type IN ('card_sale', 'topup', 'bonus', 'zone', 'extension',
                                                'cinema', 'machine', 'transfer', 'correction')),
    device_id  INTEGER REFERENCES devices(id),
    user_id    INTEGER REFERENCES users(id),
    request_id TEXT    UNIQUE,
    created_at TEXT    NOT NULL DEFAULT (datetime('now')),
    CHECK (device_id IS NOT NULL OR user_id IS NOT NULL)
);

CREATE TRIGGER ledger_no_delete
BEFORE DELETE ON ledger
BEGIN
    SELECT RAISE(ABORT, 'ledger is append-only: delete not allowed');
END;

CREATE TRIGGER ledger_no_update
BEFORE UPDATE ON ledger
BEGIN
    SELECT RAISE(ABORT, 'ledger is append-only: update not allowed');
END;