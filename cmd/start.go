package cmd

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/stan-rudyi/cloud-native-devops/internal/telemetry"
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

		logger := slog.New(
			slog.NewJSONHandler(os.Stdout, nil),
		)

		ctx, stop := signal.NotifyContext(
			context.Background(),
			os.Interrupt,
			syscall.SIGTERM,
		)
		defer stop()

		obs, shutdown, err := telemetry.New(
			ctx,
			appVersion,
			logger,
		)
		if err != nil {
			return fmt.Errorf("telemetry initialization: %w", err)
		}

		defer func() {
			shutdownCtx, cancel := context.WithTimeout(
				context.Background(),
				15*time.Second,
			)
			defer cancel()

			if err := shutdown(shutdownCtx); err != nil {
				logger.Error("Telemetry shutdown failed")
			}
		}()

		client := &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(
				req *http.Request,
				via []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		}

		b, err := tele.NewBot(tele.Settings{
			Token: token,
			Poller: &tele.LongPoller{
				Timeout: 10 * time.Second,
			},
			Synchronous: true,
			OnError: func(err error, c tele.Context) {
				logger.Error("Telegram bot operation failed")
			},
		})
		if err != nil {
			return errors.New("Telegram bot initialization failed")
		}

		call := func(
			ctx context.Context,
			method string,
			payload any,
		) error {
			return obs.CallTelegram(
				ctx,
				client,
				"https://api.telegram.org",
				token,
				method,
				payload,
			)
		}

		send := func(
			ctx context.Context,
			c tele.Context,
			text string,
			extra map[string]any,
		) error {
			if c.Chat() == nil {
				return errors.New("Telegram chat is missing")
			}

			payload := map[string]any{
				"chat_id": c.Chat().ID,
				"text":    text,
			}

			for key, value := range extra {
				payload[key] = value
			}

			return call(ctx, "sendMessage", payload)
		}

		wrap := func(
			command string,
			handler func(context.Context, tele.Context) error,
		) tele.HandlerFunc {
			return func(c tele.Context) error {
				return obs.Observe(
					ctx,
					command,
					func(requestCtx context.Context) error {
						return handler(requestCtx, c)
					},
				)
			}
		}

		menu := &tele.ReplyMarkup{}
		btn := menu.Data("Press me", "press")

		b.Handle("/start", wrap("start",
			func(ctx context.Context, c tele.Context) error {
				return send(
					ctx, c,
					"Hello! I'm a simple Go bot 👋",
					nil,
				)
			},
		))

		b.Handle("/help", wrap("help",
			func(ctx context.Context, c tele.Context) error {
				return send(
					ctx, c,
					"Available commands:\n/start — greeting\n/help — help\n/button — show a button",
					nil,
				)
			},
		))

		b.Handle("/button", wrap("button",
			func(ctx context.Context, c tele.Context) error {
				return send(ctx, c, "Button:", map[string]any{
					"reply_markup": map[string]any{
						"inline_keyboard": [][]map[string]any{
							{
								{
									"text":          "Press me",
									"callback_data": btn.CallbackUnique(),
								},
							},
						},
					},
				})
			},
		))

		b.Handle(&btn, wrap("callback",
			func(ctx context.Context, c tele.Context) error {
				if c.Callback() == nil {
					return errors.New("Telegram callback is missing")
				}

				return call(
					ctx,
					"answerCallbackQuery",
					map[string]any{
						"callback_query_id": c.Callback().ID,
						"text":              "Pressed!",
					},
				)
			},
		))

		b.Handle(tele.OnText, wrap("text",
			func(ctx context.Context, c tele.Context) error {
				if c.Message() == nil {
					return errors.New("Telegram message is missing")
				}

				return send(
					ctx,
					c,
					"You wrote: "+c.Text(),
					map[string]any{
						"reply_parameters": map[string]any{
							"message_id": c.Message().ID,
						},
					},
				)
			},
		))

		go func() {
			<-ctx.Done()
			logger.Info("Shutting down Telegram bot")
			b.Stop()
		}()

		logger.Info(
			"Telegram bot started",
			"service", "tgbot",
			"version", appVersion,
		)

		b.Start()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
