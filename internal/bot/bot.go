package bot

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"jmd-bot/internal/codeforces"
	"jmd-bot/internal/commands"
	"jmd-bot/internal/config"

	"github.com/bwmarrin/discordgo"
)

type Bot struct {
	Session     *discordgo.Session
	Config      *config.Config
	AllProblems []codeforces.Problem
	CmdHandler  *commands.Handler
}

// New creates a new Bot instance
func New(cfg *config.Config) (*Bot, error) {
	session, err := discordgo.New("Bot " + cfg.Token)
	if err != nil {
		return nil, fmt.Errorf("error creating Discord session: %w", err)
	}

	log.Println("Fetching Codeforces problems...")
	problems, err := codeforces.FetchProblems()
	if err != nil {
		return nil, fmt.Errorf("could not fetch problems: %w", err)
	}
	log.Printf("Successfully cached %d problems.", len(problems))

	bot := &Bot{
		Session:     session,
		Config:      cfg,
		AllProblems: problems,
	}

	bot.CmdHandler = commands.NewHandler(bot.AllProblems)

	return bot, nil
}

func (b *Bot) Start() {
	b.Session.AddHandler(b.CmdHandler.HandleInteraction)

	err := b.Session.Open()
	if err != nil {
		log.Fatalf("Error opening connection: %v", err)
	}

	b.CmdHandler.RegisterCommands(b.Session, b.Config.GuildID)

	log.Println("Bot is now running. Press CTRL-C to exit.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	log.Println("Shutting down bot...")
	b.CmdHandler.RemoveCommands(b.Session, b.Config.GuildID)
	b.Session.Close()
}
