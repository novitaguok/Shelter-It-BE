package service

import (
	"context"
	"shelter-it-be/internal/domain"
	"shelter-it-be/internal/repository"

	"github.com/google/uuid"
)

type SocialService interface {
	SyncUser(ctx context.Context, userID uuid.UUID, req *domain.SyncUserRequest) (*domain.UserProfile, error)
	GetProfile(ctx context.Context, targetID uuid.UUID, viewerID *uuid.UUID) (*domain.UserProfile, error)
	ToggleFollow(ctx context.Context, followerID, followingID uuid.UUID) (bool, error)
	ApplyForAdoption(ctx context.Context, applicantID, petID uuid.UUID, msg string) (*domain.AdoptionApplication, error)
}

type DefaultSocialService struct {
	socialRepo repository.SocialRepository
	// TODO: add pet repo
}

func NewSocialService(socialRepo repository.SocialRepository) SocialService {
	// TODO: pet repo param
	return &DefaultSocialService{
		socialRepo: socialRepo,
	}
}

func (s *DefaultSocialService) SyncUser(ctx context.Context, userID uuid.UUID,
	req *domain.SyncUserRequest) (*domain.UserProfile, error) {
	return s.socialRepo.UpsertUser(ctx, userID, req)
}

func (s *DefaultSocialService) GetProfile(ctx context.Context, targetID uuid.UUID,
	viewerID *uuid.UUID) (*domain.UserProfile, error) {
	return s.socialRepo.GetUserByID(ctx, targetID, viewerID)
}

func (s *DefaultSocialService) ToggleFollow(ctx context.Context, followerID, followingID uuid.UUID) (bool, error) {
	return s.ToggleFollow(ctx, followerID, followingID)
}

func (s *DefaultSocialService) ApplyForAdoption(ctx context.Context, applicantID, petID uuid.UUID,
	msg string) (*domain.AdoptionApplication, error) {
	// TODO: implement later
	panic("implement me")
}
