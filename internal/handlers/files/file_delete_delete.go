package files

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/files"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	filesservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/files"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// FileDeleteDeleteHandler removes a file of the current user.
type FileDeleteDeleteHandler struct {
	filesService filesservice.Service
}

// NewFileDeleteDeleteHandler creates the handler.
func NewFileDeleteDeleteHandler(filesService filesservice.Service) *FileDeleteDeleteHandler {
	return &FileDeleteDeleteHandler{filesService: filesService}
}

// Process handles DELETE /api/file/delete.
func (h *FileDeleteDeleteHandler) Process(
	ctx context.Context,
	request api.FileDeleteDeleteRequestObject,
) (api.FileDeleteDeleteResponseObject, error) {
	id := utils.Value(request.Params.Id)
	if id == "" {
		return nil, apperr.BadRequest("Invalid file id")
	}

	if err := h.filesService.DeleteFile(ctx, id, requestctx.Actor(ctx).ID); err != nil {
		return nil, err
	}

	return api.FileDeleteDelete200JSONResponse{Message: "File deleted successfully"}, nil
}
