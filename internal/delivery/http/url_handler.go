package http

import (
	"go-url-shortener/internal/service"

	"github.com/gofiber/fiber/v2"
)

type URLHandler struct {
	svc service.URLService
}

func NewURLHandler(svc service.URLService) *URLHandler {
	return &URLHandler{svc: svc}
}

// Request struct untuk validasi input
type CreateRequest struct {
	LongURL string `json:"long_url"`
}

// Response struct agar format seragam
type WebResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// CreateShortURL handles POST /api/shorten
func (h *URLHandler) CreateShortURL(c *fiber.Ctx) error {
	var req CreateRequest

	// Parsing JSON body (mirip $request->validate() di Laravel)
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(WebResponse{
			Status: 400,
			Message: "Invalid request body",
		})
	}

	// Panggil service
	result, err:= h.svc.CreateShortURL(c.Context(), req.LongURL)
	if err != nil {
		return c.Status(500).JSON(WebResponse{
			Status: 500,
			Message: err.Error(),
		})
	}

	return c.Status(201).JSON(WebResponse{
		Status: 201,
		Message: "Success shorten URL",
		Data: result,
	})
}

// Redirect handles GET /:shortCode
func (h *URLHandler) Redirect(c *fiber.Ctx) error {
	shortCode := c.Params("shortCode")

	longUrl, err := h.svc.GetLongURL(c.Context(), shortCode)
	if err != nil {
		return c.Status(404).JSON(WebResponse {
			Status: 404,
			Message: "URL not found",
		})
	}

	// redirect ke URL asli (HTTP 301/302)
	return c.Redirect(longUrl, fiber.StatusFound)
}