package gohid

type Rule struct {
	DeviceName string `json:"device_name"`
	Phys       string `json:"phys"`
	Uniq       string `json:"uniq"`
	EventInput []byte `json:"event_input"`
	// Action is run through /bin/sh -c when the event matches the rule.
	Action string `json:"action"`
}

type ServiceConfig struct {
	Rules []Rule `json:"rules"`
}
