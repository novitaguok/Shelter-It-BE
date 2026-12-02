package handler

import (
	"shelter-it-be/internal/domain"
	"shelter-it-be/internal/middleware"
	"shelter-it-be/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type SocialHandler struct {
	service  service.SocialService
	validate *validator.Validate
}

func NewSocialHandler(service service.SocialService, validate *validator.Validate) *SocialHandler {
	return &SocialHandler{
		service:  service,
		validate: validate,
	}
}

func (h *SocialHandler) SyncUser(c fiber.Ctx) error {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		return mapErrorToHttp(c, err)
	}

	var req domain.SyncUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return mapErrorToHttp(c, domain.ErrInvalidInput)
	}

	if err := h.validate.Struct(&req); err != nil {
		return mapErrorToHttp(c, domain.ErrValidation)
	}

	profile, err := h.service.SyncUser(c, userID, &req)
	if err != nil {
		return mapErrorToHttp(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(profile)
}

func (h *SocialHandler) GetProfile(c fiber.Ctx) error {
	idParam := c.Params("id")
	var targetID uuid.UUID
	var err error
	viewerID := middleware.GetOptionalUserID(c)

}
