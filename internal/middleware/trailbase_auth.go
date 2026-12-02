package middleware

import (
	"fmt"
	"shelter-it-be/internal/domain"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const UserIDKey = "current_user_id"

func TrailBaseAuth(jwtSecret string, optional bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			if optional {
				return c.Next()
			}
			return c.Status(fiber.StatusUnauthorized).
				JSON(fiber.Map{"status": "Missing Authorization header"})
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			if optional {
				return c.Next()
			}
			return c.Status(fiber.StatusUnauthorized).
				JSON(fiber.Map{"status": "Invalid bearer token format"})
		}

		tokenString := parts[1]
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v",
					t.Header["alg"])
			}
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			if optional {
				return c.Next()
			}
			return c.Status(fiber.StatusUnauthorized).
				JSON(fiber.Map{"status": "Invalid or expired authorization" +
					" token"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			if optional {
				return c.Next()
			}
			return c.Status(fiber.StatusUnauthorized).
				JSON(fiber.Map{"status": "Invalid token payload structure"})
		}

		subStr, ok := claims["sub"].(string)
		if !ok {
			if optional {
				return c.Next()
			}
			return c.Status(fiber.StatusUnauthorized).
				JSON(fiber.Map{"status": "Missing sub claim in token"})
		}

		userID, err := uuid.Parse(subStr)
		if err != nil {
			if optional {
				return c.Next()
			}
			return c.Status(fiber.StatusUnauthorized).
				JSON(fiber.Map{"status": "Invalid user UUID format in token sub"})
		}

		c.Locals(UserIDKey, userID)
		return c.Next()
	}
}

func GetUserID(c fiber.Ctx) (uuid.UUID, error) {
	val := c.Locals(UserIDKey)
	userID, ok := val.(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return uuid.Nil, domain.ErrUnauthorized
	}
	return userID, nil
}

func GetOptionalUserID(c fiber.Ctx) *uuid.UUID {
	val := c.Locals(UserIDKey)
	userID, ok := val.(uuid.UUID)
	if !ok || userID == uuid.Nil {
		return nil
	}
	return &userID
}
