package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/DerPeter77/gohid"
)

func TestCreateEmptyConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	if err := createEmptyConfig(path); err != nil {
		t.Fatalf("createEmptyConfig() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}

	var config gohid.ServiceConfig
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if config.Rules == nil || len(config.Rules) != 0 {
		t.Fatalf("Rules = %#v, want an empty non-nil slice", config.Rules)
	}

	if err := createEmptyConfig(path); err == nil {
		t.Fatal("createEmptyConfig() succeeded for an existing file, want an error")
	}

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() after second create error = %v", err)
	}
	if string(after) != string(data) {
		t.Fatal("existing config was modified")
	}
}

func TestRuleMatches(t *testing.T) {
	device := gohid.RawDeviceInfo{
		Name: "Keyboard",
		Phys: "usb-1/input0",
		Uniq: "device-1",
	}
	rule := gohid.Rule{
		DeviceName: "Keyboard",
		Phys:       "usb-1/input0",
		Uniq:       "device-1",
		EventInput: []byte{1, 2, 3},
		Action:     "true",
	}

	tests := []struct {
		name   string
		device gohid.RawDeviceInfo
		event  []byte
		want   bool
	}{
		{name: "matching device and event", device: device, event: []byte{1, 2, 3}, want: true},
		{name: "different event", device: device, event: []byte{1, 2, 4}},
		{name: "different name", device: gohid.RawDeviceInfo{Name: "Other", Phys: device.Phys, Uniq: device.Uniq}, event: []byte{1, 2, 3}},
		{name: "different phys", device: gohid.RawDeviceInfo{Name: device.Name, Phys: "other", Uniq: device.Uniq}, event: []byte{1, 2, 3}},
		{name: "different uniq", device: gohid.RawDeviceInfo{Name: device.Name, Phys: device.Phys, Uniq: "other"}, event: []byte{1, 2, 3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ruleMatches(rule, test.device, test.event); got != test.want {
				t.Fatalf("ruleMatches() = %v, want %v", got, test.want)
			}
		})
	}
}
