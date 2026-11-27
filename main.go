package main

import (
	"tinygo.org/x/bluetooth"
)

var (
	adapter = bluetooth.DefaultAdapter
	ftms    = bluetooth.New16BitUUID(0x1826) // fitness machine service
	hrs     = bluetooth.New16BitUUID(0x180D) // heart rate monitor service
)

func main() {
	// Enable BLE interface.
	must("enable BLE stack", adapter.Enable())

	devices := make(map[string]bluetooth.ScanResult)

	// Start scanning.
	println("scanning...")
	err := adapter.Scan(func(adapter *bluetooth.Adapter, device bluetooth.ScanResult) {
		if device.HasServiceUUID(ftms) || device.HasServiceUUID(hrs) {

			_, exists := devices[device.Address.String()]
			if !exists {
				devices[device.Address.String()] = device
				println("found device:", device.Address.String(), device.RSSI, device.LocalName())
			}
		}
	})
	must("start scan", err)
}

func must(action string, err error) {
	if err != nil {
		panic("failed to " + action + ": " + err.Error())
	}
}
