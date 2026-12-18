//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const (
	appName    = "MacSwitch"
	appVersion = "1.2.0"
)

// Hotkey modifier bits (generic left/right).
const (
	modCtrl  uint32 = 1 << 0
	modAlt   uint32 = 1 << 1
	modShift uint32 = 1 << 2
	modWin   uint32 = 1 << 3
)

// Keyboard layout profiles (Mac-side modifier behavior seen by the user).
const (
	layoutPC      = "pc"      // Win = Command, Alt = Option, Ctrl = Control
	layoutMac     = "mac"     // Left Alt = Command, Left Win = Option, Ctrl = Control
	layoutWinCtrl = "winctrl" // Left Ctrl = Command, Left Win = Control, Alt = Option
)

type config struct {
	Hotkey     string `json:"hotkey"`                // legacy preset name: pause, scrolllock, f12, insert, or custom
	HotkeyVK   uint32 `json:"hotkey_vk,omitempty"`   // virtual key code of the main key
	HotkeyMods uint32 `json:"hotkey_mods,omitempty"` // modCtrl | modAlt | modShift | modWin
	Layout     string `json:"layout,omitempty"`      // pc | mac | winctrl
	TCPPort    int    `json:"tcp_port"`
	UDPPort    int    `json:"udp_port"`
}

func defaultConfig() config {
	return config{Hotkey: "pause", HotkeyVK: VK_PAUSE, Layout: layoutPC, TCPPort: 47321, UDPPort: 47321}
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.Getenv("APPDATA")
	}
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, appName, "config.json")
}

func logsDir() string {
	dir := os.Getenv("LOCALAPPDATA")
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, appName)
}

func logFilePath() string {
	return filepath.Join(logsDir(), "macswitch.log")
}

func hotkeyVKFor(name string) uint32 {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "pause":
		return VK_PAUSE
	case "scrolllock":
		return VK_SCROLLLOCK
	case "f12":
		return VK_F12
	case "insert":
		return VK_INSERT
	}
	return 0
}

func hotkeyNameForVK(vk uint32) string {
	switch vk {
	case VK_PAUSE:
		return "pause"
	case VK_SCROLLLOCK:
		return "scrolllock"
	case VK_F12:
		return "f12"
	case VK_INSERT:
		return "insert"
	}
	return "custom"
}

func normalizeLayout(layout string) string {
	switch strings.ToLower(strings.TrimSpace(layout)) {
	case layoutMac:
		return layoutMac
	case layoutWinCtrl:
		return layoutWinCtrl
	default:
		return layoutPC
	}
}

func layoutDisplayName(layout string) string {
	switch normalizeLayout(layout) {
	case layoutMac:
		return "Mac düzeni"
	case layoutWinCtrl:
		return "Ctrl = Cmd"
	default:
		return "PC klavyesi"
	}
}

func layoutDescription(layout string) string {
	switch normalizeLayout(layout) {
	case layoutMac:
		return "Sol Alt = Cmd · Sol Win = Option · Ctrl = Control"
	case layoutWinCtrl:
		return "Sol Ctrl = Cmd · Sol Win = Control · Alt = Option"
	default:
		return "Win = Cmd · Alt = Option · Ctrl = Control"
	}
}

func nextLayout(layout string) string {
	switch normalizeLayout(layout) {
	case layoutPC:
		return layoutMac
	case layoutMac:
		return layoutWinCtrl
	default:
		return layoutPC
	}
}

func loadConfig() config {
	c := defaultConfig()
	path := configPath()
	data, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(data, &c)
	}
	c.Layout = normalizeLayout(c.Layout)
	if c.HotkeyVK == 0 {
		if vk := hotkeyVKFor(c.Hotkey); vk != 0 {
			c.HotkeyVK = vk
		} else {
			c.Hotkey = "pause"
			c.HotkeyVK = VK_PAUSE
		}
	}
	c.HotkeyMods &= modCtrl | modAlt | modShift | modWin
	if c.Hotkey == "" {
		c.Hotkey = hotkeyNameForVK(c.HotkeyVK)
	}
	if c.TCPPort < 1024 || c.TCPPort > 65535 {
		c.TCPPort = 47321
	}
	if c.UDPPort < 1024 || c.UDPPort > 65535 {
		c.UDPPort = 47321
	}
	if err != nil {
		if e := saveConfig(c); e != nil {
			log.Printf("config create failed: %v", e)
		}
	}
	return c
}

func saveConfig(c config) error {
	path := configPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0644)
}

// vkDisplayName returns a short user-facing label for common keys.
func vkDisplayName(vk uint32) string {
	switch {
	case vk >= 'A' && vk <= 'Z':
		return string(rune(vk))
	case vk >= '0' && vk <= '9':
		return string(rune(vk))
	case vk >= 0x70 && vk <= 0x87: // F1..F24
		return fmt.Sprintf("F%d", vk-0x70+1)
	}
	switch vk {
	case 0x08:
		return "Backspace"
	case 0x09:
		return "Tab"
	case 0x0D:
		return "Enter"
	case VK_PAUSE:
		return "Pause / Break"
	case 0x14:
		return "Caps Lock"
	case 0x1B:
		return "Esc"
	case 0x20:
		return "Space"
	case 0x21:
		return "Page Up"
	case 0x22:
		return "Page Down"
	case 0x23:
		return "End"
	case 0x24:
		return "Home"
	case 0x25:
		return "Sol Ok"
	case 0x26:
		return "Yukarı Ok"
	case 0x27:
		return "Sağ Ok"
	case 0x28:
		return "Aşağı Ok"
	case VK_INSERT:
		return "Insert"
	case 0x2E:
		return "Delete"
	case 0x90:
		return "Num Lock"
	case VK_SCROLLLOCK:
		return "Scroll Lock"
	case 0xBA:
		return ";"
	case 0xBB:
		return "="
	case 0xBC:
		return ","
	case 0xBD:
		return "-"
	case 0xBE:
		return "."
	case 0xBF:
		return "/"
	case 0xC0:
		return "`"
	case 0xDB:
		return "["
	case 0xDC:
		return "\\"
	case 0xDD:
		return "]"
	case 0xDE:
		return "'"
	case 0x5B:
		return "Sol Windows"
	case 0x5C:
		return "Sağ Windows"
	case 0x5D:
		return "Menu"
	}
	return fmt.Sprintf("Tuş 0x%02X", vk)
}

func hotkeyModsLabel(mods uint32) string {
	parts := make([]string, 0, 4)
	if mods&modCtrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&modAlt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&modShift != 0 {
		parts = append(parts, "Shift")
	}
	if mods&modWin != 0 {
		parts = append(parts, "Win")
	}
	return strings.Join(parts, " + ")
}

func hotkeyConfigLabel(vk, mods uint32) string {
	key := vkDisplayName(vk)
	if mods == 0 {
		return key
	}
	return hotkeyModsLabel(mods) + " + " + key
}
