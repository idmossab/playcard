package service

import (
	"database/sql"
	"errors"
	"strings"

	"panda-land/internal/store"
	"panda-land/internal/tokens"
)

var (
	ErrBadKind       = errors.New("bad_kind")
	ErrBadPrice      = errors.New("bad_price")
	ErrNameTaken     = errors.New("name_taken")
	ErrUnknownDevice = errors.New("unknown_device")
)

// ListDevices returns every device, without api keys.
func ListDevices(conn *sql.DB) ([]store.DeviceInfo, error) {
	return store.ListDevices(conn)
}

// CreateDevice adds a device and returns it with its new api_key.
// This is the only time the key is shown.
func CreateDevice(conn *sql.DB, name, kind string, price *int64) (store.DeviceInfo, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return store.DeviceInfo{}, "", ErrBadRequest
	}
	if !deviceKindOK(kind) {
		return store.DeviceInfo{}, "", ErrBadKind
	}
	if !devicePriceOK(kind, price) {
		return store.DeviceInfo{}, "", ErrBadPrice
	}

	_, taken, err := store.DeviceByName(conn, name)
	if err != nil {
		return store.DeviceInfo{}, "", err
	}
	if taken {
		return store.DeviceInfo{}, "", ErrNameTaken
	}

	apiKey, err := tokens.NewSecret()
	if err != nil {
		return store.DeviceInfo{}, "", err
	}
	id, err := store.InsertDevice(conn, name, kind, price, apiKey)
	if err != nil {
		return store.DeviceInfo{}, "", err
	}
	return store.DeviceInfo{ID: id, Name: name, Kind: kind, Price: price, Active: true}, apiKey, nil
}

// UpdateDevice changes a device's price and/or active flag.
// A nil price or active means "keep the current value".
func UpdateDevice(conn *sql.DB, name string, price *int64, active *bool) (store.DeviceInfo, error) {
	device, err := findDevice(conn, name)
	if err != nil {
		return store.DeviceInfo{}, err
	}
	if price != nil {
		device.Price = price
	}
	if active != nil {
		device.Active = *active
	}
	if !devicePriceOK(device.Kind, device.Price) {
		return store.DeviceInfo{}, ErrBadPrice
	}

	if err := store.UpdateDevice(conn, device.ID, device.Price, device.Active); err != nil {
		return store.DeviceInfo{}, err
	}
	return device, nil
}

// NewDeviceKey gives a device a new api_key and returns it. The old key stops working at once.
func NewDeviceKey(conn *sql.DB, name string) (string, error) {
	device, err := findDevice(conn, name)
	if err != nil {
		return "", err
	}
	apiKey, err := tokens.NewSecret()
	if err != nil {
		return "", err
	}
	if err := store.SetDeviceKey(conn, device.ID, apiKey); err != nil {
		return "", err
	}
	return apiKey, nil
}

// findDevice returns the device with this name, or ErrUnknownDevice.
func findDevice(conn *sql.DB, name string) (store.DeviceInfo, error) {
	device, found, err := store.DeviceByName(conn, strings.TrimSpace(name))
	if err != nil {
		return store.DeviceInfo{}, err
	}
	if !found {
		return store.DeviceInfo{}, ErrUnknownDevice
	}
	return device, nil
}

// deviceKindOK tells if the kind is one the schema allows.
func deviceKindOK(kind string) bool {
	switch kind {
	case "machine", "zone_door", "cinema_door", "cashier", "tv":
		return true
	}
	return false
}

// devicePriceOK: a machine needs a price > 0. Other devices do not use a price.
func devicePriceOK(kind string, price *int64) bool {
	if kind != "machine" {
		return true
	}
	return price != nil && *price > 0
}
