package setup

import (
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/unsplash"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/posts"
	coversrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/covers"
	postsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/posts"
	commentsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/comments"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/covers"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/postsearch"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/workers"
)

const (
	reserveRefillDelay    = time.Minute
	reserveRefillInterval = 3 * time.Hour
)

func (c *container) registerPosts() error {
	coversService, err := c.newCoversService()
	if err != nil {
		return err
	}

	postsRepository := postsrepo.New(c.blogDB)
	commentsService := commentsservice.New(postsRepository, c.usersRepository)
	postsService := postsservice.New(postsservice.Dependencies{
		Posts:       postsRepository,
		Users:       c.usersRepository,
		Covers:      coversService,
		Search:      postsearch.New(c.config.Clients.OpenSearch.BaseURL, c.logger),
		Translation: c.translationService,
		Logger:      c.logger,
	})

	return c.mount(api.Handlers{
		PostListGetHandler:          posts.NewPostListGetHandler(postsService),
		PostDetailsGetHandler:       posts.NewPostDetailsGetHandler(postsService),
		PostLatestGetHandler:        posts.NewPostLatestGetHandler(postsService),
		PostSearchGetHandler:        posts.NewPostSearchGetHandler(postsService),
		PostNewPostHandler:          posts.NewPostNewPostHandler(postsService, c.auditService),
		PostIdEditPatchHandler:      posts.NewPostIDEditPatchHandler(postsService, c.auditService),
		PostIdEditPutHandler:        posts.NewPostIDEditPutHandler(postsService, c.auditService),
		PostIdPublishPostHandler:    posts.NewPostIDPublishPostHandler(postsService, c.auditService),
		PostIdPublishPatchHandler:   posts.NewPostIDPublishPatchHandler(postsService, c.auditService),
		PostIdPublishPutHandler:     posts.NewPostIDPublishPutHandler(postsService, c.auditService),
		PostIdDeleteDeleteHandler:   posts.NewPostIDDeleteDeleteHandler(postsService, c.auditService),
		PostIdViewPostHandler:       posts.NewPostIDViewPostHandler(postsService),
		PostIdCommentsPostHandler:   posts.NewPostIDCommentsPostHandler(commentsService, c.auditService),
		PostIdCommentsPutHandler:    posts.NewPostIDCommentsPutHandler(commentsService, c.auditService),
		PostIdCommentsDeleteHandler: posts.NewPostIDCommentsDeleteHandler(commentsService, c.auditService),
		AdminPostsIdPutHandler:      posts.NewAdminPostsIDPutHandler(postsService),
		AdminPostsIdDeleteHandler:   posts.NewAdminPostsIDDeleteHandler(postsService),
	})
}

// newCoversService talks to Unsplash only in the background, and only when there is a key.
func (c *container) newCoversService() (covers.Service, error) {
	repository := coversrepo.New(c.blogDB)
	options := c.config.Clients.Unsplash

	if options.APIKey == "" {
		return covers.New(repository, nil, c.logger)
	}

	service, err := covers.New(repository, unsplash.New(options.BaseURL, options.APIKey), c.logger)
	if err != nil {
		return nil, err
	}

	c.workers.Add(workers.Job{
		Name:     "refill cover reserve",
		Delay:    reserveRefillDelay,
		Interval: reserveRefillInterval,
		Run:      service.RefillReserve,
	})
	// This job works until the shutdown. The interval only starts it again after a panic.
	c.workers.Add(workers.Job{Name: "report used photos", Interval: time.Second, Run: service.ReportDownloads})

	return service, nil
}
