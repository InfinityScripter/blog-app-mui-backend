// Package converters turns entities into API types that several handlers return.
package converters

import (
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/definitions"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// PublicUser returns the account without secrets.
func PublicUser(user entities.User) definitions.PublicUser {
	return definitions.PublicUser{
		LegacyID:        user.ID,
		Id:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		GoogleId:        user.GoogleID,
		YandexId:        user.YandexID,
		AvatarURL:       user.AvatarURL,
		IsEmailVerified: user.IsEmailVerified,
		Role:            string(user.Role),
		CreatedAt:       timestamp.New(user.CreatedAt),
		UpdatedAt:       timestamp.New(user.UpdatedAt),
	}
}
