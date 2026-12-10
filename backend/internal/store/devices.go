package store

import (
	"database/sql"
	"errors"
)

// DeviceInfo is a device as the admin sees it (never with its api_key).
type DeviceInfo struct {
	ID     int64
	Name   string
	Kind   string
	Price  *int64 // nil when the device has no price
	Active bool
}

// ListDevices returns every device, oldest first.
func ListDevices(conn *sql.DB) ([]DeviceInfo, error) {
	rows, err := conn.Query(`SELECT id, name, kind, price, active FROM devices ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	devices := []DeviceInfo{}
	for rows.Next() {
		var d DeviceInfo
		if err := rows.Scan(&d.ID, &d.Name, &d.Kind, &d.Price, &d.Active); err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

// DeviceByName returns the device with this name, if there is one.
func DeviceByName(conn *sql.DB, name string) (d DeviceInfo, found bool, err error) {
	err = conn.QueryRow(
		`SELECT id, name, kind, price, active FROM devices WHERE name = ?`, name,
	).Scan(&d.ID, &d.Name, &d.Kind, &d.Price, &d.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return DeviceInfo{}, false, nil
	}
	return d, err == nil, err
}

// InsertDevice adds an active device and returns its id.
func InsertDevice(conn *sql.DB, name, kind string, price *int64, apiKey string) (int64, error) {
	res, err := conn.Exec(
		`INSERT INTO devices (name, kind, price, api_key) VALUES (?, ?, ?, ?)`, name, kind, price, apiKey,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateDevice saves a device's price and active flag.
func UpdateDevice(conn *sql.DB, deviceID int64, price *int64, active bool) error {
	_, err := conn.Exec(`UPDATE devices SET price = ?, active = ? WHERE id = ?`, price, active, deviceID)
	return err
}

// SetDeviceKey gives a device a new api_key. The old key stops working at once.
func SetDeviceKey(conn *sql.DB, deviceID int64, apiKey string) error {
	_, err := conn.Exec(`UPDATE devices SET api_key = ? WHERE id = ?`, apiKey, deviceID)
	return err
}
