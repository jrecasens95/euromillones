package handlers

import (
	"errors"
	"time"

	"euromillones/internal/repositories"
	"euromillones/internal/services"

	"github.com/gofiber/fiber/v2"
)

const SessionCookie = "euromillones_session"

type AuthHandler struct {
	service      *services.AuthService
	cookieSecure bool
}

func NewAuthHandler(service *services.AuthService, cookieSecure bool) *AuthHandler {
	return &AuthHandler{service: service, cookieSecure: cookieSecure}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&input); err != nil {
		return badRequest(c, err)
	}
	user, token, expiresAt, err := h.service.Login(input.Email, input.Password)
	if errors.Is(err, repositories.ErrInvalidCredentials) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "credenciales inválidas"})
	}
	if err != nil {
		return serverError(c, err)
	}
	h.setCookie(c, token, expiresAt)
	return c.JSON(user)
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	user, err := h.service.CurrentUser(c.Cookies(SessionCookie))
	if errors.Is(err, repositories.ErrInvalidCredentials) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "sesión no válida"})
	}
	if err != nil {
		return serverError(c, err)
	}
	return c.JSON(user)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	if err := h.service.Logout(c.Cookies(SessionCookie)); err != nil {
		return serverError(c, err)
	}
	h.setCookie(c, "", time.Unix(0, 0))
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *AuthHandler) setCookie(c *fiber.Ctx, value string, expires time.Time) {
	sameSite := fiber.CookieSameSiteLaxMode
	if h.cookieSecure {
		sameSite = fiber.CookieSameSiteNoneMode
	}
	c.Cookie(&fiber.Cookie{
		Name: SessionCookie, Value: value, Path: "/", HTTPOnly: true,
		Secure: h.cookieSecure, SameSite: sameSite, Expires: expires,
	})
}
