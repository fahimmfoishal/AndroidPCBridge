package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// BridgeConfig holds portable settings saved beside AndroidPCBridge.exe.
type BridgeConfig struct {
	DeviceIP               string `json:"deviceIp"`
	DevicePort             int    `json:"devicePort"`
	DeviceSerial           string `json:"deviceSerial"`
	PreferWifi             bool   `json:"preferWifi"`
	EnableAudio            bool   `json:"enableAudio"`
	MaxFPS                 int    `json:"maxFps"`
	VideoBitRate           string `json:"videoBitRate"`
	StayAwake              bool   `json:"stayAwake"`
	TurnScreenOff          bool   `json:"turnScreenOff"`
	AutoLaunchWhatsApp     bool   `json:"autoLaunchWhatsApp"`
	EnableCallAlert        bool   `json:"enableCallAlert"`
	CallPollIntervalMs     int    `json:"callPollIntervalMs"`
	AutoBringToFrontOnCall bool   `json:"autoBringToFrontOnCall"`
	PlayRingSoundOnPC      bool   `json:"playRingSoundOnPc"`
	UpdateURL              string `json:"updateUrl"`
	AutoCheckUpdate        bool   `json:"autoCheckUpdate"`
	PerformanceMode        string `json:"performanceMode"`
	MaxSize                int    `json:"maxSize"`
	UseUHIDMouse           bool   `json:"useUhidMouse"`
	StartWithWindows       bool   `json:"startWithWindows"`
}

func DefaultConfig() BridgeConfig {
	return BridgeConfig{
		DeviceIP:               "",
		DevicePort:             5555,
		DeviceSerial:           "",
		PreferWifi:             true,
		EnableAudio:            true,
		MaxFPS:                 60,
		VideoBitRate:           "2M",
		StayAwake:              true,
		TurnScreenOff:          false,
		AutoLaunchWhatsApp:     false,
		EnableCallAlert:        true,
		CallPollIntervalMs:     1200,
		AutoBringToFrontOnCall: true,
		PlayRingSoundOnPC:      true,
		UpdateURL:              "https://raw.githubusercontent.com/fahimmfoishal/AndroidPCBridge/main/version.json",
		AutoCheckUpdate:        true,
		PerformanceMode:        "smooth",
		MaxSize:                1024,
		UseUHIDMouse:           false,
		StartWithWindows:       false,
	}
}

func LoadConfigFromPath(path string) BridgeConfig {
	cfg := DefaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig()
	}
	if cfg.DevicePort <= 0 {
		cfg.DevicePort = 5555
	}
	if cfg.MaxFPS <= 0 {
		cfg.MaxFPS = 60
	}
	if cfg.VideoBitRate == "" {
		cfg.VideoBitRate = "2M"
	}
	if cfg.CallPollIntervalMs < 600 {
		cfg.CallPollIntervalMs = 1200
	}
	if cfg.UpdateURL == "" {
		cfg.UpdateURL = DefaultConfig().UpdateURL
	}
	mode := cfg.PerformanceMode
	if mode != "ultra" && mode != "smooth" && mode != "balanced" && mode != "hd" {
		cfg.PerformanceMode = "smooth"
	}
	return cfg
}

func SaveConfigToPath(path string, cfg BridgeConfig) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func AppBaseDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func ConfigFilePath() string {
	return filepath.Join(AppBaseDir(), "config.json")
}
