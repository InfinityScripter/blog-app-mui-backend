package files

import (
	"bytes"
	"context"
	"net/url"
	"strings"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/files"
	filesservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/files"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// FileIDGetHandler shows a picture.
type FileIDGetHandler struct {
	filesService filesservice.Service
}

// NewFileIDGetHandler creates the handler.
func NewFileIDGetHandler(filesService filesservice.Service) *FileIDGetHandler {
	return &FileIDGetHandler{filesService: filesService}
}

// Process handles GET /api/file/{id}.
func (h *FileIDGetHandler) Process(ctx context.Context, request api.FileIdGetRequestObject) (api.FileIdGetResponseObject, error) {
	// A file never changes under its id, so the id is enough to recognise a copy.
	tag := `"` + request.Id + `"`

	if hasTag(utils.Value(request.Params.IfNoneMatch), tag) {
		if err := h.filesService.CheckFile(ctx, request.Id); err != nil {
			return nil, err
		}

		return api.FileIdGet304Response{Headers: api.FileIdGet304ResponseHeaders{ETag: tag}}, nil
	}

	file, err := h.filesService.GetFile(ctx, request.Id)
	if err != nil {
		return nil, err
	}

	// A browser must never run a stored file as a page of our domain, so anything except a picture is a download.
	contentType, disposition := "application/octet-stream", "attachment"
	if filesservice.IsPicture(file.ContentType) {
		contentType, disposition = file.ContentType, "inline"
	}

	return api.FileIdGet200ImageResponse{
		Body:          bytes.NewReader(file.Data),
		ContentType:   contentType,
		ContentLength: int64(len(file.Data)),
		Headers: api.FileIdGet200ResponseHeaders{
			ETag:                tag,
			XContentTypeOptions: "nosniff",
			ContentDisposition:  disposition + `; filename="` + url.PathEscape(file.OriginalName) + `"`,
		},
	}, nil
}

// hasTag looks for the tag in an If-None-Match header. A proxy may mark a tag as weak, it is still the same file.
func hasTag(header, tag string) bool {
	for known := range strings.SplitSeq(header, ",") {
		known = strings.TrimPrefix(strings.TrimSpace(known), "W/")
		if known == tag || known == "*" {
			return true
		}
	}

	return false
}
