package commands

import "github.com/bwmarrin/discordgo"

var helpCommand = &discordgo.ApplicationCommand{
	Name:        "help",
	Description: "Shows a list of all available commands and how to use them.",
}

func (h *Handler) handleHelp(s *discordgo.Session, i *discordgo.InteractionCreate) {
	embed := &discordgo.MessageEmbed{
		Title:       "Bot Help Guide",
		Description: "Here's a breakdown of all my commands. Good luck with the problems!",
		Color:       0x4a90e2,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "`/random`", Value: "Fetches a set of random problems based on your criteria."},
			{
				Name: "Options for `/random`",
				Value: "• `rating`: A number like `1500` or a range like `1400-1600`.\n" +
					"• `tags`: One or more tags like `dp graphs`.\n" +
					"• `count`: How many problems to find (1-10).\n" +
					"• `show-tags`: `False` to hide the tags line in the result.",
			},
			{Name: "`/daily-challenge set`", Value: "Schedules a daily problem to be sent to the current channel at a specific time."},
			{
				Name:  "Options for `/daily-challenge set`",
				Value: "• `time`: The time in UTC to post the problem (e.g., `09:00` or `15:30`).\n" + "• `rating`: The rating/range for the daily problems.\n" + "• `tags`: Specific tags for the daily problems.",
			},
			{Name: "`/daily-challenge stop`", Value: "Cancels any daily challenge that is currently active in the current channel."},
		},
	}
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Embeds: []*discordgo.MessageEmbed{embed}},
	})
}
