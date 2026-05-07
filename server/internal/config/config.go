package config

import (
	"github.com/joho/godotenv"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"

	"log"
)

var K = koanf.New(".")

func Load() {
	godotenv.Load()

	err := K.Load(
		env.Provider("", ".", func(s string) string {
			return s
		}), nil)

	if err != nil {
		log.Fatalf("error loading config: %v", err)
	}
}
