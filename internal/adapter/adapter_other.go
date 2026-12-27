//go:build !linux

// Package adapter selects the Bluetooth adapter the commands use.
package adapter

import (
	"errors"

	"tinygo.org/x/bluetooth"
)

// Get returns the default adapter. Choosing one by name is only supported on Linux.
func Get(name string) (*bluetooth.Adapter, error) {
	if name != "" {
		return nil, errors.New("choosing an adapter by name is only supported on Linux")
	}
	return bluetooth.DefaultAdapter, nil
}
