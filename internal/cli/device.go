package cli

// AutoSelectDevice reuses the startup device list for interactive selection.
func (c *Console) AutoSelectDevice() {
	devices, err := c.devices.ListDevices()
	if err != nil {
		return
	}
	switch len(devices) {
	case 0:
		c.println("Warning: no ADB devices connected.")
	case 1:
		if err := c.devices.SelectDevice(devices[0]); err == nil {
			c.printf("Auto-selected device: %s\n", devices[0])
		}
	default:
		c.chooseDevice(devices)
	}
}

func selectDevice(c *cmd) {
	devices, err := c.devices.ListDevices()
	if err != nil {
		c.printf("Failed to list devices: %v\n", err)
		return
	}
	if len(devices) == 0 {
		c.println("No devices connected")
		return
	}
	c.chooseDevice(devices)
}

func (c *Console) chooseDevice(devices []string) {
	c.println("Connected devices:")
	for i, s := range devices {
		c.printf("  %d. %s\n", i+1, s)
	}
	idx, ok := c.choose("Select device number: ", len(devices))
	if !ok {
		return
	}
	serial := devices[idx]
	if err := c.devices.SelectDevice(serial); err != nil {
		c.printf("Select device failed: %v\n", err)
		return
	}
	c.printf("Using device: %s\n", serial)
}

func connectWifi(c *cmd) {
	addr := c.prompt("Host:port (e.g. 192.168.1.5:5555): ")
	if err := c.devices.ConnectWifi(addr); err != nil {
		c.printf("Connect failed: %v\n", err)
		return
	}
	c.printf("Connected to %s\n", addr)
}

func disconnectWifi(c *cmd) {
	addr := c.prompt("Host:port to disconnect: ")
	if err := c.devices.DisconnectWifi(addr); err != nil {
		c.printf("Disconnect failed: %v\n", err)
		return
	}
	c.printf("Disconnected from %s\n", addr)
}
