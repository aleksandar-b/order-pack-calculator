package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultPort      = "8080"
	defaultPackSizes = "250,500,1000,2000,5000"
)

type AppConfig struct {
	Port      string
	PackSizes []int
}

func Load() (AppConfig, error) {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = defaultPort
	}

	packSizesValue := strings.TrimSpace(os.Getenv("PACK_SIZES"))
	if packSizesValue == "" {
		packSizesValue = defaultPackSizes
	}

	packSizes, err := ParsePackSizesCSV(packSizesValue)
	if err != nil {
		return AppConfig{}, fmt.Errorf("load config: %w", err)
	}

	return AppConfig{
		Port:      port,
		PackSizes: packSizes,
	}, nil
}

func ParsePackSizesCSV(value string) ([]int, error) {
	parts := strings.Split(value, ",")
	packSizes := make([]int, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}

		size, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("parse pack sizes: %q is not a valid integer", trimmed)
		}
		packSizes = append(packSizes, size)
	}

	if len(packSizes) == 0 {
		return nil, fmt.Errorf("parse pack sizes: at least one pack size is required")
	}

	return packSizes, nil
}
