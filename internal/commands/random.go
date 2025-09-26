package commands

import (
	"fmt"
	"strconv"
	"strings"

	"jmd-bot/internal/codeforces"

	"github.com/bwmarrin/discordgo"
)

var randomCommand = &discordgo.ApplicationCommand{
	Name:        "random",
	Description: "Get random Codeforces problems.",
	Options: []*discordgo.ApplicationCommandOption{
		{Type: discordgo.ApplicationCommandOptionString, Name: "rating", Description: "Specific rating (e.g., 1500) or a range (e.g., 1400-1600)."},
		{Type: discordgo.ApplicationCommandOptionString, Name: "tags", Description: "Space-separated tags (e.g., 'dp graphs')."},
		{Type: discordgo.ApplicationCommandOptionInteger, Name: "count", Description: "Number of problems to fetch (default 5, max 10)."},
		{Type: discordgo.ApplicationCommandOptionBoolean, Name: "show-tags", Description: "Set to false to hide tags in the output (default: true)."},
	},
}

func (h *Handler) handleRandom(s *discordgo.Session, i *discordgo.InteractionCreate) {
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})

	options := i.ApplicationCommandData().Options
	optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
	for _, opt := range options {
		optionMap[opt.Name] = opt
	}

	minRating, maxRating := 0, 5000
	var tags []string
	count := 5
	showTags := true

	if opt, ok := optionMap["rating"]; ok {
		var err error
		minRating, maxRating, err = parseRatingRange(opt.StringValue())
		if err != nil {
			sendErrorResponse(s, i, "Invalid rating format. Use a number (e.g., `1500`) or a range (e.g., `1400-1600`).")
			return
		}
	}
	if opt, ok := optionMap["tags"]; ok {
		tags = strings.Fields(strings.ToLower(opt.StringValue()))
	}
	if opt, ok := optionMap["count"]; ok {
		count = int(opt.IntValue())
		if count > 10 {
			count = 10
		}
		if count < 1 {
			count = 1
		}
	}
	if opt, ok := optionMap["show-tags"]; ok {
		showTags = opt.BoolValue()
	}

	if len(tags) == 0 && minRating == 0 && maxRating == 5000 {
		sendErrorResponse(s, i, "Please provide at least a rating or a tag to search for.")
		return
	}

	problems, err := codeforces.FilterAndSelectProblems(h.allProblems, minRating, maxRating, tags, count)
	if err != nil {
		sendErrorResponse(s, i, "Sorry, I couldn't find any problems matching your criteria.")
		return
	}

	embed := &discordgo.MessageEmbed{
		Title: "Here Are Your Random Problems!", Description: "Good luck, have fun! 💻", Color: 0x4a90e2, Fields: []*discordgo.MessageEmbedField{},
	}
	for _, p := range problems {
		problemURL := fmt.Sprintf("https://codeforces.com/problemset/problem/%d/%s", p.ContestID, p.Index)
		var fieldValue string
		if showTags {
			tagsStr := strings.Join(p.Tags, ", ")
			fieldValue = fmt.Sprintf("[Link to Problem](%s)\n**Tags**: %s", problemURL, tagsStr)
		} else {
			fieldValue = fmt.Sprintf("[Link to Problem](%s)", problemURL)
		}
		embed.Fields = append(embed.Fields, &discordgo.MessageEmbedField{
			Name: fmt.Sprintf("🧩 %s (Rating: %d)", p.Name, p.Rating), Value: fieldValue,
		})
	}
	s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
}

func parseRatingRange(ratingStr string) (min, max int, err error) {
	parts := strings.Split(ratingStr, "-")
	if len(parts) == 2 {
		min, err = strconv.Atoi(parts[0])
		if err == nil {
			max, err = strconv.Atoi(parts[1])
		}
	} else {
		min, err = strconv.Atoi(ratingStr)
		max = min
	}
	return
}
