package config

import (
	"os"
	"encoding/json"

	"path/filepath"

)

type Config struct {
	url string `json:"db_url"`
	username string `json:"current_user_name"`
}

func getConfigFilePath() (string, error){
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configPath := filepath.Join(home, ".gatorconfig.json")
	return configPath, err
}

func Read () (Config, error){
	configPath,_ := getConfigFilePath()
	data, err := os.ReadFile(configPath)
	if err != nil {
		return Config{}, err
	}

	var config Config

	err = json.Unmarshal(data, &config)
	if err != nil {
		return Config{}, err
	}
	return config, err
}

func (c Config) SetUser(username string) error {
	configPath,_ := getConfigFilePath()
	c.username = username
	jsonData, err := json.Marshal(c)
	if err != nil {
			return err
		}
	err = os.WriteFile(configPath, jsonData, 0666)
	if err != nil {
		return err
	}
	return nil
}