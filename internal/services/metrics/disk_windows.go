package metrics

import (
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// disk measures nothing: Windows has no statfs, and the service runs there only for the browser specs of the site.
func (s *service) disk() *entities.DiskMetrics {
	return nil
}
