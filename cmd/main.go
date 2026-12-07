package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
			// Print each event as a Rule that can be copied into the service config.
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

					for data := range ch {
						rule := gohid.Rule{
							DeviceName: deviceInfo.Name,
							Phys:       deviceInfo.Phys,
							Uniq:       deviceInfo.Uniq,
							EventInput: data,
						}
						encoded, err := json.MarshalIndent(rule, "", "  ")
						if err != nil {
							log.Printf("Could not format event from device %s: %v", deviceInfo.Name, err)
							continue
						}

						output.Lock()
						fmt.Println(string(encoded))
						output.Unlock()
					}
				}(deviceInfo)
			}
			readers.Wait()
		case "init":
			configPath, err := defaultConfigPath()
			if err != nil {
				log.Fatal(err)
			}

			if err := createEmptyConfig(configPath); err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Created config: %s\n", configPath)
		case "service":
			configPath, err := defaultConfigPath()
			if err != nil {
				log.Fatal(err)
			}
			if len(os.Args) > 2 {
				configPath = os.Args[2]
			}
			if err := runService(configPath); err != nil {
				log.Fatal(err)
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

func defaultConfigPath() (string, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("could not locate executable: %w", err)
	}
	return filepath.Join(filepath.Dir(executablePath), "config.json"), nil
}

func createEmptyConfig(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return fmt.Errorf("could not create config %s: %w", path, err)
	}

	config := gohid.ServiceConfig{Rules: []gohid.Rule{}}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(config); err != nil {
		if closeErr := file.Close(); closeErr != nil {
			return fmt.Errorf("could not write config %s: %v (close failed: %w)", path, err, closeErr)
		}
		return fmt.Errorf("could not write config %s: %w", path, err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("could not close config %s: %w", path, err)
	}

	return nil
}

func runService(configPath string) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("could not read config %s: %w", configPath, err)
	}

	var config gohid.ServiceConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("could not parse config %s: %w", configPath, err)
	}
	for i, rule := range config.Rules {
		if strings.TrimSpace(rule.Action) == "" {
			return fmt.Errorf("rule %d has an empty action", i)
		}
	}

	devices, err := gohid.GetAllUsbDevices()
	if err != nil {
		return fmt.Errorf("could not enumerate USB devices: %w", err)
	}

	var readers sync.WaitGroup
	var actions sync.WaitGroup
	for _, deviceInfo := range devices {
		readers.Add(1)
		go func(deviceInfo gohid.RawDeviceInfo) {
			defer readers.Done()

			events, err := gohid.NewDevice(deviceInfo.Path).Read()
			if err != nil {
				log.Printf("Could not read from device %s (%s): %v", deviceInfo.Name, deviceInfo.Path, err)
				return
			}

			log.Printf("Listening to device %s (%s)", deviceInfo.Name, deviceInfo.Path)
			for event := range events {
				for _, rule := range config.Rules {
					if !ruleMatches(rule, deviceInfo, event) {
						continue
					}

					startAction(rule.Action, deviceInfo.Name, &actions)
				}
			}
		}(deviceInfo)
	}
	readers.Wait()
	actions.Wait()
	return nil
}

func startAction(action, deviceName string, actions *sync.WaitGroup) {
	command := exec.Command("/bin/sh", "-c", action)
	if err := command.Start(); err != nil {
		log.Printf("Could not start action for device %s: %v", deviceName, err)
		return
	}

	actions.Add(1)
	go func() {
		defer actions.Done()
		if err := command.Wait(); err != nil {
			log.Printf("Action failed for device %s: %v", deviceName, err)
		}
	}()
}

func ruleMatches(rule gohid.Rule, device gohid.RawDeviceInfo, event []byte) bool {
	return rule.DeviceName == device.Name &&
		rule.Phys == device.Phys &&
		rule.Uniq == device.Uniq &&
		bytes.Equal(rule.EventInput, event)
}
