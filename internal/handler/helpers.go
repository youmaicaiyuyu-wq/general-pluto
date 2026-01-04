package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/datatypes"

	"github.com/youmaicaiyuyu-wq/general-pluto/internal/database"
	"github.com/youmaicaiyuyu-wq/general-pluto/internal/model"
)

const (
	tokenKeyPrefix = "auth:token:"
	tokenTTL       = 24 * time.Hour
)

type tokenPayload struct {
	UserID   uint64   `json:"userId"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
}

func getUserByUsername(ctx context.Context, username string) (*model.Users, error) {
	user := &model.Users{}
	err := database.GetDB().WithContext(ctx).Where("username = ?", username).First(user).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}

func parseRoles(raw *datatypes.JSON) []string {
	if raw == nil || len(*raw) == 0 {
		return nil
	}

	var roles []string
	if err := json.Unmarshal(*raw, &roles); err != nil {
		return nil
	}
	return roles
}

func newAccessToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func storeToken(ctx context.Context, token string, payload tokenPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return database.GetRedisCli().Set(ctx, tokenKeyPrefix+token, data, tokenTTL).Err()
}

func loadToken(ctx context.Context, token string) (*tokenPayload, error) {
	if token == "" {
		return nil, nil
	}
	value, err := database.GetRedisCli().Get(ctx, tokenKeyPrefix+token).Result()
	if err != nil {
		if errors.Is(err, database.ErrCacheNotFound) {
			return nil, nil
		}
		return nil, err
	}

	var payload tokenPayload
	if err := json.Unmarshal([]byte(value), &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func deleteToken(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return database.GetRedisCli().Del(ctx, tokenKeyPrefix+token).Err()
}

func extractBearerToken(authHeader string) string {
	if authHeader == "" {
		return ""
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 {
		return ""
	}
	if strings.ToLower(parts[0]) != "bearer" {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
