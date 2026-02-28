package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DbUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

const configFileName = "/.gatorconfig.json"

func Read() (Config, error) {
	configFilePath, err := getConfigFilePath()

	if err != nil {
		return Config{}, err
	}

	bytes, err := os.ReadFile(configFilePath)

	if err != nil {
		return Config{}, err
	}

	var config Config

	if err := json.Unmarshal(bytes, &config); err != nil {
		return Config{}, err
	}

	fmt.Println(config)

	return config, nil
}

func (c Config) SetUser(username string) error {
	config, err := Read()

	if err != nil {
		return nil
	}

	config.CurrentUserName = username

	return write(config)
}

func write(cfg Config) error {
	configFilePath, err := getConfigFilePath()

	if err != nil {
		return nil
	}

	bytes, err := json.Marshal(cfg)

	if err != nil {
		return nil
	}

	return os.WriteFile(configFilePath, bytes, 0644)
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()

	if err != nil {
		return "", nil
	}

	return homeDir + configFileName, nil
}
