-- Prices (points)
INSERT INTO settings (key, value) VALUES ('card_price',     '20');
INSERT INTO settings (key, value) VALUES ('min_topup',      '10');

INSERT INTO settings (key, value) VALUES ('zone_1p_1h',     '30');
INSERT INTO settings (key, value) VALUES ('zone_1p_2h',     '50');
INSERT INTO settings (key, value) VALUES ('zone_1p_3h',     '70');
INSERT INTO settings (key, value) VALUES ('zone_2p_1h',     '50');
INSERT INTO settings (key, value) VALUES ('zone_2p_2h',     '90');
INSERT INTO settings (key, value) VALUES ('zone_2p_3h',     '120');

INSERT INTO settings (key, value) VALUES ('cinema_price',   '15');
INSERT INTO settings (key, value) VALUES ('cinema_minutes', '15');

-- Capacity and timing
INSERT INTO settings (key, value) VALUES ('zone_capacity',   '40');
INSERT INTO settings (key, value) VALUES ('cinema_capacity', '20');
INSERT INTO settings (key, value) VALUES ('grace_minutes',   '10');
INSERT INTO settings (key, value) VALUES ('warning_minutes', '5');

-- First top-up bonus
INSERT INTO settings (key, value) VALUES ('bonus_min_1', '50');
INSERT INTO settings (key, value) VALUES ('bonus_pct_1', '5');
INSERT INTO settings (key, value) VALUES ('bonus_min_2', '100');
INSERT INTO settings (key, value) VALUES ('bonus_pct_2', '10');

-- Opening hours (local time)
INSERT INTO settings (key, value) VALUES ('hours_mon', '10:00-20:00');
INSERT INTO settings (key, value) VALUES ('hours_tue', '10:00-20:00');
INSERT INTO settings (key, value) VALUES ('hours_wed', '10:00-20:00');
INSERT INTO settings (key, value) VALUES ('hours_thu', '10:00-20:00');
INSERT INTO settings (key, value) VALUES ('hours_fri', '14:00-20:00');
INSERT INTO settings (key, value) VALUES ('hours_sat', '10:00-20:00');
INSERT INTO settings (key, value) VALUES ('hours_sun', '10:00-20:00');

-- Devices (dev keys, replaced in production)
INSERT INTO devices (name, kind, price, api_key) VALUES ('machine-1', 'machine', 10, 'dev-machine-1');
INSERT INTO devices (name, kind, price, api_key) VALUES ('machine-2', 'machine', 10, 'dev-machine-2');
INSERT INTO devices (name, kind, price, api_key) VALUES ('machine-3', 'machine', 10, 'dev-machine-3');
INSERT INTO devices (name, kind, price, api_key) VALUES ('machine-4', 'machine', 10, 'dev-machine-4');
INSERT INTO devices (name, kind, price, api_key) VALUES ('machine-5', 'machine', 10, 'dev-machine-5');
INSERT INTO devices (name, kind, price, api_key) VALUES ('machine-6', 'machine', 10, 'dev-machine-6');
INSERT INTO devices (name, kind, price, api_key) VALUES ('machine-7', 'machine', 10, 'dev-machine-7');
INSERT INTO devices (name, kind, price, api_key) VALUES ('machine-8', 'machine', 15, 'dev-machine-8');

INSERT INTO devices (name, kind, api_key) VALUES ('zone-door',   'zone_door',   'dev-zone-door');
INSERT INTO devices (name, kind, api_key) VALUES ('cinema-door', 'cinema_door', 'dev-cinema-door');
INSERT INTO devices (name, kind, api_key) VALUES ('cashier',     'cashier',     'dev-cashier');
INSERT INTO devices (name, kind, api_key) VALUES ('tv',          'tv',          'dev-tv');