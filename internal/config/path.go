package Config

import (
	"os"
	"path/filepath"
)

func GlobalConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cass", "config.yaml"), nil
}
