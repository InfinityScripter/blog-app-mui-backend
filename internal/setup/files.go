package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/files"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/files"
	filesrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/files"
	filesservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/files"
)

func (c *container) registerFiles() error {
	service := filesservice.New(filesrepo.New(c.blogDB))

	return c.mount(api.Handlers{
		UploadPostHandler:       files.NewUploadPostHandler(service),
		FileIdGetHandler:        files.NewFileIDGetHandler(service),
		FileDeleteDeleteHandler: files.NewFileDeleteDeleteHandler(service),
	})
}
