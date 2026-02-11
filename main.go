package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"

	"ha-tg-bot/config"
	"ha-tg-bot/handler"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{}))

	cfg, err := config.Load()
	if err != nil {
		log.Error("ошибка конфига", slog.String("error", err.Error()))
		os.Exit(1)
	}

	bot, err := telego.NewBot(cfg.TelegramToken)
	if err != nil {
		log.Error("ошибка бота", slog.String("error", err.Error()))
		os.Exit(1)
	}

	me, err := bot.GetMe(context.Background())
	if err != nil {
		log.Error("не удалось подключиться", slog.String("error", err.Error()))
		os.Exit(1)
	}
	log.Info("бот запущен", slog.String("username", me.Username))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	updates, err := bot.UpdatesViaLongPolling(ctx, nil)
	if err != nil {
		log.Error("ошибка long polling", slog.String("error", err.Error()))
		os.Exit(1)
	}

	bh, _ := th.NewBotHandler(bot, updates)
	handler.Register(bh, log, cfg)

	go func() {
		log.Info("ожидаю команды")
		_ = bh.Start()
	}()

	<-ctx.Done()
	log.Info("завершение работы")
	_ = bh.Stop()
	fmt.Println("Бот остановлен")
}
