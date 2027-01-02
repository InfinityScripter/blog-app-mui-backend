package dogs

import (
	"context"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/dogs"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsadmin"
)

// DogsAdminLoginPostHandler opens an admin session.
type DogsAdminLoginPostHandler struct {
	adminService dogsadmin.Service
}

// NewDogsAdminLoginPostHandler creates the handler.
func NewDogsAdminLoginPostHandler(adminService dogsadmin.Service) *DogsAdminLoginPostHandler {
	return &DogsAdminLoginPostHandler{adminService: adminService}
}

// Process handles POST /api/dogs/admin/login.
func (h *DogsAdminLoginPostHandler) Process(
	_ context.Context,
	request api.DogsAdminLoginPostRequestObject,
) (api.DogsAdminLoginPostResponseObject, error) {
	token, err := h.adminService.Login(request.Body.Password)
	if err != nil {
		return nil, err
	}

	return api.DogsAdminLoginPost200JSONResponse{Success: true, Data: api.Session{Token: token}}, nil
}
