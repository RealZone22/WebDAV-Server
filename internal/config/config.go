package config

import (
	"GameNode/internal/shared"
	"encoding/json"
	"errors"
	"os"
)

func LoadConfig() error {
	var err error
	if _, err = os.Stat("config.json"); errors.Is(err, os.ErrNotExist) {
		err = createConfig()
		if err != nil {
			return err
		}
	}

	err = readConfig()
	return err
}

func readConfig() error {
	file, err := os.Open("config.json")
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			shared.Logger.Error().Err(err).Msg("Failed to close file")
			return
		}
	}(file)

	var cfg shared.Config
	err = json.NewDecoder(file).Decode(&cfg)
	if err != nil {
		return err
	}

	shared.ConfigInstance = &cfg
	return nil
}

func createConfig() error {
	file, err := os.Create("config.json")
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			shared.Logger.Error().Err(err).Msg("Failed to close file")
			return
		}
	}(file)

	data, err := json.MarshalIndent(shared.Config{}, "", " ")
	if err != nil {
		return err
	}

	_, err = file.Write(data)
	if err != nil {
		return err
	}

	return errors.New("config.json not found, created new one")
}
