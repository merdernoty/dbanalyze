package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ActiveProject string            `yaml:"active_project"`
	Projects      map[string]string `yaml:"projects"`
}

func Default() Config {
	return Config{
		ActiveProject: "",
		Projects:      map[string]string{},
	}
}

func Marshal(c Config) ([]byte, error) {
	return yaml.Marshal(c)
}

func Load(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return Config{}, err
	}
	if c.Projects == nil {
		c.Projects = map[string]string{}
	}
	return c, nil
}

func Save(path string, c Config) error {
	b, err := Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
