package setup

import (
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/newsletter"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/handlers/newsletter"
	newsletterrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/newsletter"
	newsletterservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/newsletter"
)

func (c *container) registerNewsletter() error {
	service := newsletterservice.New(newsletterrepo.New(c.blogDB), c.mailer, c.config.URLs.Frontend, c.logger)

	return c.mount(api.Handlers{
		NewsletterSubscribePostHandler:  newsletter.NewNewsletterSubscribePostHandler(service, c.auditService),
		NewsletterConfirmGetHandler:     newsletter.NewNewsletterConfirmGetHandler(service, c.auditService),
		NewsletterUnsubscribeGetHandler: newsletter.NewNewsletterUnsubscribeGetHandler(service, c.auditService),
		NewsletterSendPostHandler:       newsletter.NewNewsletterSendPostHandler(service, c.auditService, c.workers),
	})
}
