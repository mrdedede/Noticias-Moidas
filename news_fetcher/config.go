package newsfetcher

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Defaults struct {
		UserAgent   string        `yaml:"user_agent"`
		MinInterval time.Duration `yaml:"min_interval"`
		Timeout     time.Duration `yaml:"timeout"`
	} `yaml:"defaults"`
	Sources []MediaOutlet `yaml:"sources"`
}

func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
