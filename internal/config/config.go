package config

import "os"

type Config struct{ Address string }

func Load() Config {
	addr := os.Getenv("SKYROUTE_ADDR")
	if addr == "" {
		addr = ":18080"
	}
	return Config{Address: addr}
}
