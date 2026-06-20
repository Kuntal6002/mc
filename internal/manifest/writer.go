package manifest

import (
	"os"

	"gopkg.in/yaml.v3"
)

func Write(path string, m Manifest) error {
	data, err := yaml.Marshal(m)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
