package setup

import (
	"os"

	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/systemmetrics"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/metrics"
	metricsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/metrics"
	metricsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/metrics"
)

func (c *container) registerMetrics() error {
	metricsService := metricsservice.New(metricsrepo.New(c.blogDB), os.DirFS("/"), c.logger)

	return c.mount(api.Handlers{AdminSystemMetricsGetHandler: metrics.NewAdminSystemMetricsGetHandler(metricsService)})
}
