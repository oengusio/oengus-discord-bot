package slashHandlers

import (
	"fmt"
	"oenugs-bot/globals"

	"github.com/bwmarrin/discordgo"
)

// select count(id), date_part('year', start_date) as year from marathon group by year order by year;
func OengusStats(s *discordgo.Session, i *discordgo.InteractionCreate) {
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			// Flags:
			// Content: "Hey there! Congratulations, you just executed your first slash command",
			Embeds: []*discordgo.MessageEmbed{
				{
					Fields: []*discordgo.MessageEmbedField{
						{
							Name: "Bot stats",
							Value: fmt.Sprintf(
								"**Guilds (cached)**: %d",
								len(s.State.Guilds),
							),
						},
						{
							Name: "Yearly marathon stats",
							Value: "**Marathons in 2018**: 2\n" +
								"**Marathons in 2019**: 14\n" +
								"**Marathons in 2020**: 159\n" +
								"**Marathons in 2021**: 247\n" +
								"**Marathons in 2022**: 260\n" +
								"**Marathons in 2023**: 274\n" +
								"**Marathons in 2024**: 241\n" +
								"**Marathons in 2025**: 220\n" +
								"**Marathons in 2026**: 211\n" +
								"**Marathons in 2030**: 1 (who are you?)",
						},
					},
				},
			},
		},
	})
}

func BotInvite(s *discordgo.Session, i *discordgo.InteractionCreate) {
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			// Flags:
			Content: "Invite me with this link: <" + globals.ShortUrl + "/bot>",
		},
	})
}

func DiscordInvite(s *discordgo.Session, i *discordgo.InteractionCreate) {
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			// Flags:
			Content: "You can join the Oengus discord by clicking this link: <" + globals.ShortUrl + "/discord>",
		},
	})
}
