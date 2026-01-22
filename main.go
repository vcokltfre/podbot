package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/vcokltfre/podgo"
)

var command = discord.SlashCommandCreate{
	Name:        "lookup",
	Description: "Lookup pronouns for a domain",
	Options: []discord.ApplicationCommandOption{
		&discord.ApplicationCommandOptionString{
			Name:        "domain",
			Description: "The domain to lookup pronouns for",
			Required:    true,
		},
	},
	IntegrationTypes: []discord.ApplicationIntegrationType{
		discord.ApplicationIntegrationTypeGuildInstall,
		discord.ApplicationIntegrationTypeUserInstall,
	},
	Contexts: []discord.InteractionContextType{
		discord.InteractionContextTypeGuild,
		discord.InteractionContextTypeBotDM,
		discord.InteractionContextTypePrivateChannel,
	},
}

func joinPronouns(pronoun podgo.Pronoun) string {
	parts := []string{
		pronoun.Subject,
		pronoun.Object,
	}
	if pronoun.PossessiveDeterminer != "" {
		parts = append(parts, pronoun.PossessiveDeterminer)
	}
	if pronoun.PossessivePronoun != "" {
		parts = append(parts, pronoun.PossessivePronoun)
	}
	if pronoun.Reflexive != "" {
		parts = append(parts, pronoun.Reflexive)
	}
	return strings.Join(parts, "/")
}

func formatPronouns(domain string, pronouns *podgo.Pronouns) string {
	if pronouns.None {
		return "This user should be referred to by name."
	}

	if !pronouns.Any && len(pronouns.Accept) == 0 {
		return "No pronouns found for this domain."
	}

	base := "Pronouns from " + domain + ":"
	if pronouns.Any {
		base += "\n- Any pronouns"
	}
	for _, p := range pronouns.Accept {
		base += "\n- " + joinPronouns(p)
		if p.Preferred {
			base += " (preferred)"
		}
	}

	return base
}

func handle(event *events.ApplicationCommandInteractionCreate) {
	data := event.SlashCommandInteractionData()
	if data.CommandName() == "lookup" {
		domain := data.String("domain")

		domain = strings.TrimPrefix(domain, "pronouns.")

		pronouns, err := podgo.GetPronounsResolved(context.Background(), domain, false)
		if err != nil {
			slog.Error("error on fetching pronouns", slog.Any("err", err))
			_ = event.CreateMessage(discord.NewMessageCreateBuilder().
				SetContent("Error fetching pronouns.").
				SetEphemeral(true).
				Build(),
			)
			return
		}

		err = event.CreateMessage(discord.NewMessageCreateBuilder().
			SetContent(formatPronouns(domain, pronouns)).
			SetEphemeral(false).
			Build(),
		)
		if err != nil {
			slog.Error("error on creating message", slog.Any("err", err))
		}
	}
}

func main() {
	token := os.Getenv("TOKEN")
	if token == "" {
		panic("TOKEN environment variable is required")
	}

	client, err := disgo.New(
		token,
		bot.WithDefaultGateway(),
		bot.WithEventListenerFunc(handle),
	)
	if err != nil {
		slog.Error("error while creating client", slog.Any("err", err))
		return
	}

	defer client.Close(context.TODO())

	if _, err = client.Rest().SetGlobalCommands(client.ApplicationID(), []discord.ApplicationCommandCreate{command}); err != nil {
		slog.Error("error while registering commands", slog.Any("err", err))
	}

	if err = client.OpenGateway(context.TODO()); err != nil {
		slog.Error("error while connecting to gateway", slog.Any("err", err))
	}

	slog.Info("bot is now running. Press CTRL-C to exit.")
	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-s
}
