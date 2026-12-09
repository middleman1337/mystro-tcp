package tcpserver

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/middleman1337/mystro-container/logging"
)

// TargetConfig is one agent the service dials.
type TargetConfig struct {
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

// InstanceConfig is one listener of the profile.
type InstanceConfig struct {
	BindIP  string         `json:"bind_ip"`
	Port    int            `json:"port"`
	Targets []TargetConfig `json:"targets"`
}

// ServerConfig is the configuration of the whole profile.
type ServerConfig struct {
	Instances []InstanceConfig `json:"instances"`
}

var (
	// Config is the configuration of the service.
	Config = ServerConfig{}
)

// InitializeLocalConfig reads the configuration of the service.
func InitializeLocalConfig() {
	if !fileExists(filepath.Join(getCwdFromExe(), "config.json")) {
		if _, err := os.Create(filepath.Join(getCwdFromExe(), "config.json")); err != nil {
			logging.LogFatalError(err, "[-] config.json doesn't exist and couldn't be created")
		}
	}
	if fileData, err := os.ReadFile("config.json"); err != nil {
		logging.LogError(err, "Failed to read in config.json file")
	} else if err = json.Unmarshal(fileData, &Config); err != nil {
		logging.LogError(err, "Failed to unmarshal config bytes")
	} else {
		logging.LogInfo("[+] Successfully read in config.json")
	}
}

// WriteLocalConfig writes the configuration of the service back.
func WriteLocalConfig() error {
	contents, err := json.MarshalIndent(Config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(getCwdFromExe(), "config.json"), contents, 644)
}

func getCwdFromExe() string {
	exe, err := os.Executable()
	if err != nil {
		log.Fatalf("[-] Failed to get path to current executable: %v", err)
	}
	return filepath.Dir(exe)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
	}
	return !info.IsDir()
}
