package repository

import (
	"context"
	"shelter-it-be/internal/domain"

	"github.com/google/uuid"
)

type SocialRepository interface {
	UpsertUser(ctx context.Context, userID uuid.UUID, req *domain.SyncUserRequest) (*domain.UserProfile, error)
	GetUserByID(ctx context.Context, targetID uuid.UUID, viewerID *uuid.UUID) (*domain.UserProfile, error)
	ToggleFollow(ctx context.Context, followerID, followingID uuid.UUID) (bool, error)
	CreateApplication(ctx context.Context, app *domain.AdoptionApplication) error
}
