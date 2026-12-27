// Package adapter selects the Bluetooth adapter the commands use.
package adapter

import "tinygo.org/x/bluetooth"

// Get returns the named HCI adapter (such as hci0), or the default one if name is empty.
func Get(name string) (*bluetooth.Adapter, error) {
	if name == "" {
		return bluetooth.DefaultAdapter, nil
	}
	return bluetooth.NewAdapter(name), nil
}
