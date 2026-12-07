package main

import (
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/DerPeter77/gohid"
)

func main() {
	if len(os.Args) > 1 {
		args := os.Args[1]

		switch args {
		case "list":
			devices_list, err := gohid.GetAllUsbDevices()
			if err != nil {
				log.Fatal(err)
			}

			fmt.Print("USB Devicelist:\n\n")
			for _, device := range devices_list {
				fmt.Printf("Gerät: \"%v\"\n", device.Name)
				fmt.Printf("  Pfad:    \"%v\"\n", device.Path)
				if device.Phys != "" {
					fmt.Printf("  Phys:    \"%v\"\n", device.Phys)
				}
				if device.Uniq != "" {
					fmt.Printf("  Uniq:    \"%v\"\n", device.Uniq)
				}
				if device.Modalias != "" {
					fmt.Printf("  Modalias:\"%v\"\n", device.Modalias)
				}
				fmt.Println()
			}
			return
		case "read":
			// Log from all devices in terminal with the name of the device in front of the data.
			devices_list, err := gohid.GetAllUsbDevices()
			if err != nil {
				log.Fatal(err)
			}

			var readers sync.WaitGroup
			var output sync.Mutex
			for _, deviceInfo := range devices_list {
				readers.Add(1)
				go func(deviceInfo gohid.RawDeviceInfo) {
					defer readers.Done()

					device := gohid.NewDevice(deviceInfo.Path)
					ch, err := device.Read()
					if err != nil {
						log.Printf("Could not read from device %s (%s): %v", deviceInfo.Name, deviceInfo.Path, err)
						return
					}

					output.Lock()
					fmt.Printf("Reading from device: %s\n", deviceInfo.Name)
					output.Unlock()

					for data := range ch {
						output.Lock()
						fmt.Printf("%s: %#+v\n", deviceInfo.Name, data)
						output.Unlock()
					}
				}(deviceInfo)
			}
			readers.Wait()
		case "service":
			if len(os.Args) > 2 {
				// configPath := os.Args[2]
			}
		case "readpath":
			if len(os.Args) > 2 {
				path := os.Args[2]

				device := gohid.NewDevice(path)
				ch, err := device.Read()
				if err != nil {
					log.Fatal(err)
				}

				for data := range ch {
					fmt.Printf("%#+v\n", data)
				}
			}
		}
	}
}
