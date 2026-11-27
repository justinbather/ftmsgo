package main

import (
	"encoding/binary"
	"fmt"

	"tinygo.org/x/bluetooth"
)

var (
	adapter   = bluetooth.DefaultAdapter
	ftms      = bluetooth.New16BitUUID(0x1826) // fitness machine service
	hrs       = bluetooth.New16BitUUID(0x180D) // heart rate service
	hrmUUID   = bluetooth.New16BitUUID(0x2A37) // heart rate measurement
	battUUID  = bluetooth.New16BitUUID(0x180F) // Battery Service
	levelUUID = bluetooth.New16BitUUID(0x2A19) // Battery Level
)

func main() {
	// Enable BLE interface.
	must("enable BLE stack", adapter.Enable())

	devices := make(map[string]bluetooth.ScanResult)

	// Start scanning.
	println("scanning...")
	err := adapter.Scan(func(adapter *bluetooth.Adapter, device bluetooth.ScanResult) {
		if device.HasServiceUUID(ftms) || device.HasServiceUUID(hrs) {

			_, exists := devices[device.LocalName()]
			if !exists {
				devices[device.LocalName()] = device
				println("found device:", device.Address.String(), device.RSSI, device.LocalName())
			}

			if device.LocalName() == "HRM200:558919" {
				adapter.StopScan()
			}
		}
	})
	must("start scan", err)
	fmt.Println("stopping scan, found hrm")
	hrm, _ := devices["HRM200:558919"]
	ch := make(chan uint16)

	dev, err := adapter.Connect(hrm.Address, bluetooth.ConnectionParams{})
	must("connect to hrm", err)
	defer dev.Disconnect()

	subHR(dev, ch)

	for bpm := range ch {
		fmt.Println("hr:", bpm)
	}
}

func subHR(hrm bluetooth.Device, out chan<- uint16) error {

	batt, err := readBattery(hrm)
	must("read battery", err)
	fmt.Printf("Battery Level: %d\n", batt)

	svcs, err := hrm.DiscoverServices([]bluetooth.UUID{hrs})
	must("get svcs", err)

	chars, err := svcs[0].DiscoverCharacteristics([]bluetooth.UUID{hrmUUID})
	must("discover characateristics", err)

	return chars[0].EnableNotifications(func(buf []byte) {
		if len(buf) < 2 {
			return
		}

		var bpm uint16
		if buf[0]&0x01 == 0 { // do we need to read one or 2 bytes?
			bpm = uint16(buf[1]) // one
		} else {
			bpm = binary.LittleEndian.Uint16(buf[1:3]) // 2, least sig first
		}
		select {
		case out <- bpm:
		default:
		}
	})

}

func readBattery(dev bluetooth.Device) (uint8, error) {
	svcs, err := dev.DiscoverServices([]bluetooth.UUID{battUUID})
	if err != nil {
		return 0, err
	}
	chars, err := svcs[0].DiscoverCharacteristics([]bluetooth.UUID{levelUUID})
	if err != nil {
		return 0, err
	}
	buf := make([]byte, 1)
	if _, err := chars[0].Read(buf); err != nil {
		return 0, err
	}
	return buf[0], nil
}

func must(action string, err error) {
	if err != nil {
		panic("failed to " + action + ": " + err.Error())
	}
}
