package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Listen  string   `yaml:"listen"`
	JWTSecret string `yaml:"jwt_secret"`
	Routes  []Route  `yaml:"routes"`
}

type Route struct {
	Path        string        `yaml:"path"`
	Target      string        `yaml:"target"`
	StripPrefix bool          `yaml:"strip_prefix"`
	Auth        bool          `yaml:"auth"`
	RateLimit   *RateLimitCfg `yaml:"rate_limit"`
	Methods     []string      `yaml:"methods"`
	Timeout     Duration      `yaml:"timeout"`
}

type RateLimitCfg struct {
	Requests int           `yaml:"requests"`
	Window   Duration      `yaml:"window"`
}

type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	dur, err := time.ParseDuration(value.Value)
	if err != nil {
		return err
	}
	d.Duration = dur
	return nil
}

func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, err
	}
	if cfg.Listen == "" {
		cfg.Listen = ":8080"
	}
	for i := range cfg.Routes {
		if cfg.Routes[i].Timeout.Duration == 0 {
			cfg.Routes[i].Timeout.Duration = 30 * time.Second
		}
	}
	return &cfg, nil
}
