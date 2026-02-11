package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"ha-tg-bot/config"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
)

func Register(bh *th.BotHandler, log *slog.Logger, cfg *config.Config) {
	log.Info("команда")
	bh.HandleMessage(func(ctx *th.Context, msg telego.Message) error {
		log.Info("команда /on",
			slog.Int64("chat_id", msg.Chat.ID),
			slog.String("from", msg.From.FirstName),
		)
		isAdmin := slices.Contains(cfg.AdminIds, msg.From.ID)
		if isAdmin {
			httpCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			postBody, _ := json.Marshal(map[string]string{
				"entity_id": "light.yeelight_main",
			})
			req, err := http.NewRequestWithContext(httpCtx, http.MethodPost, cfg.HaURL+"api/services/light/turn_on", bytes.NewBuffer(postBody))
			req.Header.Set("Authorization", "Bearer "+cfg.HaToken)
			req.Header.Set("Content-Type", "application/json")
			if err != nil {
				log.Error("ошибка создания запроса", slog.String("error", err.Error()))
				_, _ = ctx.Bot().SendMessage(ctx, tu.Message(tu.ID(msg.Chat.ID), "Ошибка: "+err.Error()))
				return nil
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				log.Error("ошибка HTTP запроса", slog.String("error", err.Error()))
				_, _ = ctx.Bot().SendMessage(ctx, tu.Message(tu.ID(msg.Chat.ID), "Ошибка запроса: "+err.Error()))
				return nil
			}
			defer resp.Body.Close()
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			log.Info("ответ получен",
				slog.Int("status", resp.StatusCode),
			)
			_, _ = ctx.Bot().SendMessage(ctx, tu.Message(tu.ID(msg.Chat.ID), "On"))
			return nil
		} else {
			_, _ = ctx.Bot().SendMessage(ctx, tu.Message(tu.ID(msg.Chat.ID), "U are not an admin"))
			return nil
		}

	}, th.CommandEqual("on"))

	bh.HandleMessage(func(ctx *th.Context, msg telego.Message) error {
		log.Info("команда /on",
			slog.Int64("chat_id", msg.Chat.ID),
			slog.String("from", msg.From.FirstName),
		)
		isAdmin := slices.Contains(cfg.AdminIds, msg.From.ID)
		if isAdmin {
			httpCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			postBody, _ := json.Marshal(map[string]string{
				"entity_id": "light.yeelight_main",
			})
			req, err := http.NewRequestWithContext(httpCtx, http.MethodPost, cfg.HaURL+"api/services/light/turn_off", bytes.NewBuffer(postBody))
			req.Header.Set("Authorization", "Bearer "+cfg.HaToken)
			req.Header.Set("Content-Type", "application/json")
			if err != nil {
				log.Error("ошибка создания запроса", slog.String("error", err.Error()))
				_, _ = ctx.Bot().SendMessage(ctx, tu.Message(tu.ID(msg.Chat.ID), "Ошибка: "+err.Error()))
				return nil
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				log.Error("ошибка HTTP запроса", slog.String("error", err.Error()))
				_, _ = ctx.Bot().SendMessage(ctx, tu.Message(tu.ID(msg.Chat.ID), "Ошибка запроса: "+err.Error()))
				return nil
			}
			defer resp.Body.Close()
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			log.Info("ответ получен",
				slog.Int("status", resp.StatusCode),
			)
			_, _ = ctx.Bot().SendMessage(ctx, tu.Message(tu.ID(msg.Chat.ID), "Off"))
			return nil
		} else {
			_, _ = ctx.Bot().SendMessage(ctx, tu.Message(tu.ID(msg.Chat.ID), "U are not an admin"))
			return nil
		}

	}, th.CommandEqual("off"))
}
