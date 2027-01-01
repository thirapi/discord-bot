// Lain Discord Bot: bot Discord seringan mungkin.
//
// Satu binary Go, satu dependensi (discordgo), tanpa database,
// tanpa web server. Bot menyambung ke Discord lewat gateway,
// jadi tidak butuh alamat publik dan bisa jalan di balik NAT.
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
)

var (
	prefix  = envOr("COMMAND_PREFIX", "!")
	started = time.Now()
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	token := strings.TrimSpace(os.Getenv("DISCORD_TOKEN"))
	if token == "" {
		log.Fatal("DISCORD_TOKEN belum diisi. Lihat README untuk cara membuat bot dan mengambil tokennya.")
	}

	session, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("gagal membuat sesi Discord: %v", err)
	}

	// Intent seminimal mungkin: hanya yang benar-benar dipakai.
	// MessageContent adalah privileged intent, harus diaktifkan
	// di Discord Developer Portal (Bot > Privileged Gateway Intents).
	session.Identify.Intents = discordgo.IntentsGuilds |
		discordgo.IntentsGuildMessages |
		discordgo.IntentsMessageContent

	session.AddHandler(onReady)
	session.AddHandler(onMessage)
	session.AddHandler(onInteraction)

	if err := session.Open(); err != nil {
		log.Fatalf("gagal menyambung ke Discord: %v", err)
	}
	defer session.Close()

	registerCommands(session)

	log.Println("Bot berjalan. Tekan Ctrl+C untuk berhenti.")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("Bot berhenti.")
}

func onReady(s *discordgo.Session, r *discordgo.Ready) {
	log.Printf("Online sebagai %s#%s di %d server", r.User.Username, r.User.Discriminator, len(r.Guilds))
	_ = s.UpdateGameStatus(0, prefix+"help")
}

// Slash command: /ping dan /help.
var commands = []*discordgo.ApplicationCommand{
	{Name: "ping", Description: "Cek apakah Lain masih online"},
	{Name: "help", Description: "Lihat perintah yang tersedia"},
}

func registerCommands(s *discordgo.Session) {
	// Kalau DISCORD_GUILD_ID diisi, command terdaftar khusus di server itu
	// dan langsung muncul. Tanpa itu, command global bisa butuh waktu
	// sampai sekitar satu jam untuk muncul di semua server.
	guildID := strings.TrimSpace(os.Getenv("DISCORD_GUILD_ID"))
	for _, cmd := range commands {
		if _, err := s.ApplicationCommandCreate(s.State.User.ID, guildID, cmd); err != nil {
			log.Printf("gagal mendaftarkan /%s: %v", cmd.Name, err)
		}
	}
}

func onInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}
	var reply string
	switch i.ApplicationCommandData().Name {
	case "ping":
		reply = pingText()
	case "help":
		reply = helpText()
	default:
		return
	}
	_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: reply},
	})
}

// Perintah teks: !ping dan !help, plus balasan saat bot di-mention.
func onMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author == nil || m.Author.Bot {
		return
	}

	content := strings.TrimSpace(m.Content)
	switch {
	case content == prefix+"ping":
		_, _ = s.ChannelMessageSend(m.ChannelID, pingText())
	case content == prefix+"help":
		_, _ = s.ChannelMessageSend(m.ChannelID, helpText())
	case mentioned(s, m):
		_, _ = s.ChannelMessageSend(m.ChannelID,
			"Halo, aku Lain. Untuk sekarang aku baru bisa `"+prefix+"ping` dan `"+prefix+"help`. "+
				"Nanti aku akan bisa diajak ngobrol dan membantu dari sini.")
	}
}

func mentioned(s *discordgo.Session, m *discordgo.MessageCreate) bool {
	for _, u := range m.Mentions {
		if u.ID == s.State.User.ID {
			return true
		}
	}
	return false
}

func pingText() string {
	return fmt.Sprintf("Pong. Aku online, sudah berjalan %s.", time.Since(started).Round(time.Second))
}

func helpText() string {
	return "**Perintah Lain**\n" +
		"`" + prefix + "ping` atau `/ping` — cek apakah aku online\n" +
		"`" + prefix + "help` atau `/help` — daftar perintah ini\n" +
		"Mention aku untuk menyapa."
}
