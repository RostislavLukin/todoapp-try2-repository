package core_logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Folder string `envconfig:"LOGGER_FOLDER"`
	Level string `envconfig:"LOGGER_LEVEL"`
}

func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("LOGGER", config); err != nil {
		return Config{}, fmt.Errorf(
			"process logger env config",
		)
	}

	return config, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("get logger config: %w", err)
		panic(err)
	}

	return config
}