// Package files answers requests about uploaded pictures.
package files

import (
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/files"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	filesservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/files"
)

const formField = "file"

// UploadPostHandler saves a picture.
type UploadPostHandler struct {
	filesService filesservice.Service
}

// NewUploadPostHandler creates the handler.
func NewUploadPostHandler(filesService filesservice.Service) *UploadPostHandler {
	return &UploadPostHandler{filesService: filesService}
}

// Process handles POST /api/upload.
func (h *UploadPostHandler) Process(
	ctx context.Context,
	request api.UploadPostRequestObject,
) (api.UploadPostResponseObject, error) {
	picture, err := readPicture(request.Body)
	if err != nil {
		return nil, explainForm(err)
	}

	picture.OwnerID = requestctx.Actor(ctx).ID

	file, err := h.filesService.SaveFile(ctx, picture)
	if err != nil {
		return nil, err
	}

	return api.UploadPost200JSONResponse{
		Message: "File uploaded successfully",
		File:    api.UploadedFile{Name: file.Name, Path: "/api/file/" + file.ID, Id: file.ID},
	}, nil
}

// readPicture takes the first file with an accepted type and skips everything else in the form.
func readPicture(form *multipart.Reader) (entities.File, error) {
	for {
		part, err := form.NextPart()
		if err != nil {
			return entities.File{}, err
		}

		// A broken header gives an empty type, and that is not a picture.
		contentType, _, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))

		if part.FormName() != formField || part.FileName() == "" || !filesservice.IsPicture(contentType) {
			continue
		}

		// One byte over the limit is enough to see that the file is too large.
		data, err := io.ReadAll(io.LimitReader(part, filesservice.MaxSize+1))

		// Old tools send names in other encodings, the database takes only UTF-8.
		name := strings.ToValidUTF8(part.FileName(), "\uFFFD")

		return entities.File{OriginalName: name, ContentType: contentType, Data: data}, err
	}
}

func explainForm(err error) error {
	if errors.Is(err, io.EOF) {
		return filesservice.ErrNoPicture
	}

	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return filesservice.ErrTooLarge
	}

	return apperr.BadRequest("Error parsing form data")
}
