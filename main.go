package main

import (
	"jmd-bot/internal/bot"
	"jmd-bot/internal/config"
	"log"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("could not load config: %v", err)
	}

	b, err := bot.New(cfg)
	if err != nil {
		log.Fatalf("could not create bot: %v", err)
	}

	b.Start()
}
