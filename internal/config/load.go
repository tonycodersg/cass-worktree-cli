package Config

import (
	"os"

	"gopkg.in/yaml.v2"
)

func LoadGlobal() (*Config, error) {
	path, _ := GlobalConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		// config not found
	}

	var cfg Config
	yaml.Unmarshal(data, &cfg)

	return &cfg, nil
}
