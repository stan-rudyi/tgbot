package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	tele "gopkg.in/telebot.v4"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the bot",
	RunE: func(cmd *cobra.Command, args []string) error {
		token := os.Getenv("TELE_TOKEN")
		if token == "" {
			return fmt.Errorf("TELE_TOKEN is not set")
		}

		b, err := tele.NewBot(tele.Settings{
			Token:  token,
			Poller: &tele.LongPoller{Timeout: 10 * time.Second},
		})
		if err != nil {
			return err
		}

		// --- inline button ---
		menu := &tele.ReplyMarkup{}
		btn := menu.Data("Press me", "press")
		menu.Inline(menu.Row(btn))

		b.Handle("/start", func(c tele.Context) error {
			return c.Send("Hello! I'm a simple Go bot 👋")
		})

		b.Handle("/help", func(c tele.Context) error {
			return c.Send("Available commands:\n/start — greeting\n/help — help\n/button — show a button")
		})

		b.Handle("/button", func(c tele.Context) error {
			return c.Send("Button:", menu)
		})

		b.Handle(&btn, func(c tele.Context) error {
			return c.Respond(&tele.CallbackResponse{Text: "Pressed!"})
		})

		// catch-all for plain text
		b.Handle(tele.OnText, func(c tele.Context) error {
			return c.Reply("You wrote: " + c.Text())
		})

		// graceful shutdown on SIGINT/SIGTERM (Kubernetes sends SIGTERM)
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		go func() {
			<-ctx.Done()
			log.Println("shutting down...")
			b.Stop()
		}()

		log.Printf("Bot @%s started (version %s)", b.Me.Username, appVersion)
		b.Start() // blocks until b.Stop()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
