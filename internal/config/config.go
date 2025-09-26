package config

import (
	"fmt"
	"os"
)

type Config struct {
	Token   string
	GuildID string
}

func Load() (*Config, error) {
	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("DISCORD_TOKEN environment variable not set")
	}

	guildID := os.Getenv("GUILD_ID")

	return &Config{
		Token:   token,
		GuildID: guildID,
	}, nil
}
