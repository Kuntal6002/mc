package manifest

import "time"

type Manifest struct {
	Name      string    `yaml:"name"`
	Type      string    `yaml:"type"`
	Version   string    `yaml:"version"`
	Java      string    `yaml:"java"`
	CreatedAt time.Time `yaml:"created_at"`
}
