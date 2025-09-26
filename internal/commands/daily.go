package commands

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"jmd-bot/internal/codeforces"

	"github.com/bwmarrin/discordgo"
)

var dailyChallengeCommand = &discordgo.ApplicationCommand{
	Name:        "daily-challenge",
	Description: "Set up or stop a daily random problem challenge.",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Name: "set", Description: "Sets up a daily problem challenge.", Type: discordgo.ApplicationCommandOptionSubCommand,
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionString, Name: "time", Description: "Time to post (HH:MM in UTC, e.g., 14:30).", Required: true},
				{Type: discordgo.ApplicationCommandOptionString, Name: "rating", Description: "Rating or range for the problems (e.g., 1600-1800)."},
				{Type: discordgo.ApplicationCommandOptionString, Name: "tags", Description: "Specific tags for the problems (e.g., 'greedy')."},
			},
		},
		{
			Name: "stop", Description: "Stops the daily problem challenge for this channel.", Type: discordgo.ApplicationCommandOptionSubCommand,
		},
	},
}

type ChallengeSettings struct {
	ChannelID string
	MinRating int
	MaxRating int
	Tags      []string
}

func (h *Handler) handleDailyChallenge(s *discordgo.Session, i *discordgo.InteractionCreate) {
	subCommand := i.ApplicationCommandData().Options[0]
	channelID := i.ChannelID

	switch subCommand.Name {
	case "set":
		if entryID, ok := h.activeChallenges[channelID]; ok {
			h.cronScheduler.Remove(entryID)
		}
		options := subCommand.Options
		optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
		for _, opt := range options {
			optionMap[opt.Name] = opt
		}

		timeStr := optionMap["time"].StringValue()
		hour, min, err := parseTime(timeStr)
		if err != nil {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: "Invalid time format. Please use `HH:MM` (e.g., `09:00`)."},
			})
			return
		}

		settings := ChallengeSettings{ChannelID: channelID, MinRating: 0, MaxRating: 5000}
		if opt, ok := optionMap["rating"]; ok {
			min, max, err := parseRatingRange(opt.StringValue())
			if err != nil {
				s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{Content: "Invalid rating format."},
				})
				return
			}
			settings.MinRating, settings.MaxRating = min, max
		}
		if opt, ok := optionMap["tags"]; ok {
			settings.Tags = strings.Fields(strings.ToLower(opt.StringValue()))
		}

		entryID, err := h.cronScheduler.AddFunc(fmt.Sprintf("%d %d * * *", min, hour), func() {
			h.sendDailyProblem(s, settings)
		})
		if err != nil {
			log.Printf("Error scheduling job for channel %s: %v", channelID, err)
			return
		}
		h.activeChallenges[channelID] = entryID

		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{Content: fmt.Sprintf("✅ Got it! I will post a daily problem here every day at **%s UTC**.", timeStr)},
		})

	case "stop":
		if entryID, ok := h.activeChallenges[channelID]; ok {
			h.cronScheduler.Remove(entryID)
			delete(h.activeChallenges, channelID)
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: "✅ Daily challenge for this channel has been stopped."},
			})
		} else {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: "There is no active daily challenge in this channel to stop."},
			})
		}
	}
}

func (h *Handler) sendDailyProblem(s *discordgo.Session, settings ChallengeSettings) {
	log.Printf("Running daily challenge for channel %s", settings.ChannelID)
	problems, err := codeforces.FilterAndSelectProblems(h.allProblems, settings.MinRating, settings.MaxRating, settings.Tags, 1)
	if err != nil {
		s.ChannelMessageSend(settings.ChannelID, "Sorry, I couldn't find a problem matching today's daily challenge criteria.")
		return
	}
	problem := problems[0]
	embed := &discordgo.MessageEmbed{
		Title: "Daily Codeforces Challenge!", Description: "Here is your problem for the day. Good luck!", Color: 0xf1c40f,
	}
	problemURL := fmt.Sprintf("https://codeforces.com/problemset/problem/%d/%s", problem.ContestID, problem.Index)
	tagsStr := strings.Join(problem.Tags, ", ")
	embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
		Name: fmt.Sprintf("🧩 %s (Rating: %d)", problem.Name, problem.Rating), Value: fmt.Sprintf("[Link to Problem](%s)\n**Tags**: %s", problemURL, tagsStr),
	})
	s.ChannelMessageSendEmbed(settings.ChannelID, embed)
}

func parseTime(timeStr string) (hour, min int, err error) {
	parts := strings.Split(timeStr, ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid format")
	}
	hour, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	min, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, err
	}
	if hour < 0 || hour > 23 || min < 0 || min > 59 {
		return 0, 0, fmt.Errorf("out of range")
	}
	return hour, min, nil
}
