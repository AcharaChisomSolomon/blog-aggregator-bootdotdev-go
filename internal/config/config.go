package config

import (
	"encoding/json"
	"fmt"
	"os"
)


const configFileName = ".gatorconfig.json"


type Config struct {
	DbURL           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func (c *Config) SetUser(name string) error {
	c.CurrentUserName = name
	return write(*c)
}


func Read() Config {
	configFilePath, err := getConfigFilePath()
	if err != nil {
		return Config{}
	}

	data, err := os.ReadFile(configFilePath)
	if err != nil {
		return Config{}
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}
	}
	return config
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s", homeDir, configFileName), nil
}

func write(cfg Config) error {
	configFilePath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	if err := os.WriteFile(configFilePath, data, 0600); err != nil {
		return err
	}
	
	return nil
}
