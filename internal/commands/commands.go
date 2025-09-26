package commands

import (
	"log"

	"jmd-bot/internal/codeforces"

	"github.com/bwmarrin/discordgo"
	"github.com/robfig/cron/v3"
)

type Handler struct {
	allProblems        []codeforces.Problem
	cronScheduler      *cron.Cron
	activeChallenges   map[string]cron.EntryID
	registeredCommands []*discordgo.ApplicationCommand
}

func NewHandler(problems []codeforces.Problem) *Handler {
	return &Handler{
		allProblems:      problems,
		cronScheduler:    cron.New(),
		activeChallenges: make(map[string]cron.EntryID),
	}
}

func (h *Handler) HandleInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type == discordgo.InteractionApplicationCommand {
		switch i.ApplicationCommandData().Name {
		case "random":
			h.handleRandom(s, i)
		case "help":
			h.handleHelp(s, i)
		case "daily-challenge":
			h.handleDailyChallenge(s, i)
		}
	}
}

func (h *Handler) RegisterCommands(s *discordgo.Session, guildID string) {
	h.cronScheduler.Start()
	log.Println("Registering commands...")

	commands := []*discordgo.ApplicationCommand{
		randomCommand,
		helpCommand,
		dailyChallengeCommand,
	}

	registered, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, guildID, commands)
	if err != nil {
		log.Fatalf("Could not register commands: %v", err)
	}
	h.registeredCommands = registered
	log.Printf("Registered %d commands.", len(registered))
}

func (h *Handler) RemoveCommands(s *discordgo.Session, guildID string) {
	h.cronScheduler.Stop()
	if guildID != "" {
		log.Println("Removing commands...")
		for _, cmd := range h.registeredCommands {
			err := s.ApplicationCommandDelete(s.State.User.ID, guildID, cmd.ID)
			if err != nil {
				log.Printf("Cannot delete '%s' command: %v", cmd.Name, err)
			}
		}
	}
}

func sendErrorResponse(s *discordgo.Session, i *discordgo.InteractionCreate, message string) {
	embed := &discordgo.MessageEmbed{
		Title: "Error", Description: message, Color: 0xff0000,
	}
	s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
}
