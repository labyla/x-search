package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	envConfigPath = "XSEARCH_CONFIG"

	configKeyCookies   = "auth.cookies"
	configKeyProxy     = "network.proxy"
	configKeyUserAgent = "network.user_agent"

	defaultTimeoutSeconds = 30
)

type Config struct {
	Auth    AuthConfig    `json:"auth"`
	Network NetworkConfig `json:"network"`
}

type AuthConfig struct {
	Cookies string `json:"cookies"`
}

type NetworkConfig struct {
	Proxy     string `json:"proxy"`
	UserAgent string `json:"user_agent"`
}

type shownConfig struct {
	Auth    shownAuthConfig    `json:"auth"`
	Network shownNetworkConfig `json:"network"`
}

type shownAuthConfig struct {
	Cookies    string `json:"cookies"`
	CookiesSet bool   `json:"cookies_set"`
}

type shownNetworkConfig struct {
	Proxy     string `json:"proxy"`
	UserAgent string `json:"user_agent"`
}

func defaultConfig() Config {
	return Config{}
}

func defaultConfigPath() (string, error) {
	if Path := strings.TrimSpace(os.Getenv(envConfigPath)); Path != "" {
		return Path, nil
	}

	HomeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(HomeDir, ".xsearch", "config.json"), nil
}

func readConfig(path string) (Config, error) {
	Config := defaultConfig()

	Data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config, nil
		}
		return Config, err
	}
	if len(strings.TrimSpace(string(Data))) == 0 {
		return Config, nil
	}
	if err := json.Unmarshal(Data, &Config); err != nil {
		return Config, fmt.Errorf("failed to decode config file: %w", err)
	}
	return Config, nil
}

func writeConfig(path string, config Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}

	Data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	Data = append(Data, '\n')
	return os.WriteFile(path, Data, 0600)
}

func setConfigValue(config *Config, key string, value string) error {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case configKeyCookies, "cookies":
		config.Auth.Cookies = value
	case configKeyProxy, "proxy":
		config.Network.Proxy = value
	case configKeyUserAgent, "user_agent":
		config.Network.UserAgent = value
	default:
		return fmt.Errorf("unknown config key %q", key)
	}
	return nil
}

func redact(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	return "********"
}

func showConfig(config Config) shownConfig {
	return shownConfig{
		Auth: shownAuthConfig{
			Cookies:    redact(config.Auth.Cookies),
			CookiesSet: strings.TrimSpace(config.Auth.Cookies) != "",
		},
		Network: shownNetworkConfig{
			Proxy:     config.Network.Proxy,
			UserAgent: config.Network.UserAgent,
		},
	}
}
