package domain

import (
	"time"

	"github.com/google/uuid"
)

type SyncUserRequest struct {
	Email     string   `json:"email" validate:"required,email"`
	Username  string   `json:"username" validate:"required,alphanum,min=3,max=30"`
	FullName  string   `json:"full_name" validate:"required,min=2,max=100"`
	Role      string   `json:"role" validate:"required,oneof=adopter shelter organization volunteer"`
	Title     *string  `json:"title,omitempty"`
	AvatarURL *string  `json:"avatar_url,omitempty"`
	Latitude  *float64 `json:"latitude,omitempty" validate:"omitempty,latitude"`
	Longitude *float64 `json:"longitude,omitempty" validate:"omitempty,longitude"`
}

type UserProfile struct {
	ID             uuid.UUID `json:"id"`
	Email          string    `json:"email"`
	Username       string    `json:"username"`
	FullName       string    `json:"full_name"`
	Role           string    `json:"role"`
	Title          *string   `json:"title,omitempty"`
	AvatarURL      *string   `json:"avatar_url,omitempty"`
	IsVerified     bool      `json:"is_verified"`
	IsFollowing    bool      `json:"is_following"`
	FollowersCount int       `json:"followers_count"`
	FollowingCount int       `json:"following_count"`
	PetsCount      int       `json:"pets_count"`
	CreatedAt      time.Time `json:"created_at"`
}

type OfferPetRequest struct {
	Name            string     `json:"name" validate:"required,min=1,max=100"`
	Species         string     `json:"species" validate:"required,oneof=Dog Cat Bird Rabbit Other"`
	Breed           string     `json:"breed" validate:"required"`
	Gender          string     `json:"gender" validate:"required,oneof=Male Female"`
	DateOfBirth     string     `json:"date_of_birth" validate:"required,datetime=2006-01-02"`
	MicrochipNumber *string    `json:"microchip_number,omitempty"`
	IsVaccinated    bool       `json:"is_vaccinated"`
	IsSpayed        bool       `json:"is_spayed"`
	IsMicrochipped  bool       `json:"is_microchipped"`
	Description     string     `json:"description" validate:"required,min=10"`
	Photos          []string   `json:"phots" validate:"required,min=1"`
	IsPrivate       bool       `json:"is_private"`
	ShelterID       *uuid.UUID `json:"shelter_id,omitempty"`
	Latitude        float64    `json:"latitude" validate:"latitude"`
	Longitude       float64    `json:"longitude" validate:"longitude"`
}

type FeedQuery struct {
	Limit        int     `query:"limit"`
	Offset       int     `query:"offset"`
	Species      string  `query:"species"`
	Search       string  `query:"search"`
	FeaturedOnly bool    `query:"featured"`
	Latitude     float64 `query:"latitude"`
	Longitude    float64 `query:"longitude"`
}
