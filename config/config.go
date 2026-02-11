package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	TelegramToken string
	HaToken       string
	HaURL         string
	AdminIds      []int64
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	tgToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if tgToken == "" {
		return nil, errors.New("TELEGRAM_BOT_TOKEN is required")
	}

	haToken := os.Getenv("HA_TOKEN")
	if haToken == "" {
		return nil, errors.New("HA_TOKEN is required")
	}

	haURL := os.Getenv("HA_URL")
	if haURL == "" {
		return nil, errors.New("HA_URL is required")
	}
	adminIds := os.Getenv("ADMIN_IDS")
	var adminIdsInt = make([]int64, 0)
	if adminIds == "" {
		return nil, errors.New("ADMIN_IDS is required")
	}
	for _, s := range strings.Split(adminIds, ",") {
		id, err := strconv.Atoi(s)
		if err != nil {
			return nil, err
		}
		adminIdsInt = append(adminIdsInt, int64(id))
	}

	return &Config{TelegramToken: tgToken, HaToken: haToken, HaURL: haURL, AdminIds: adminIdsInt}, nil
}
