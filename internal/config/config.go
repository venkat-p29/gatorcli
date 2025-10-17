package config

import (
	"encoding/json"
	"fmt"
	"os"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBUrl        string `json:"db_url"`
	CurrentUser  string `json:"current_user_name"`
}

func (cfg *Config) SetUser(name string) error {
	cfg.CurrentUser = name
	return write(*cfg)
}

func Read() (Config, error) {
	var config Config

	filePath, err := getConfigFilePath()
	if err != nil {
		return config, err
	}
	
	content, err := os.ReadFile(filePath)
	if err != nil {
		return config, err
	}

	if err := json.Unmarshal(content, &config); err != nil {
		return config, fmt.Errorf("decode json error: %w", err)
	}
	return config, nil
}

func write(cfg Config) error {
	filePath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	content, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode json error: %w", err)
	}

	_, err = file.Write(content)
	if err != nil {
		return err
	}
	return nil
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return homeDir + "/" + configFileName, nil
}
