package newsletter

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/newsletter"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	newsletterservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/newsletter"
)

// NewsletterUnsubscribeGetHandler stops the letters for one person.
type NewsletterUnsubscribeGetHandler struct {
	newsletterService newsletterservice.Service
	auditService      auditservice.Service
}

// NewNewsletterUnsubscribeGetHandler creates the handler.
func NewNewsletterUnsubscribeGetHandler(
	newsletterService newsletterservice.Service,
	auditService auditservice.Service,
) *NewsletterUnsubscribeGetHandler {
	return &NewsletterUnsubscribeGetHandler{newsletterService: newsletterService, auditService: auditService}
}

// Process handles GET /api/newsletter/unsubscribe.
func (h *NewsletterUnsubscribeGetHandler) Process(
	ctx context.Context,
	request api.NewsletterUnsubscribeGetRequestObject,
) (api.NewsletterUnsubscribeGetResponseObject, error) {
	token, err := readToken(request.Params.Token)
	if err != nil {
		return nil, err
	}

	email, err := h.newsletterService.Unsubscribe(ctx, token)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "newsletter.unsubscribed",
		TargetType: targetTypeSubscriber,
		Metadata:   map[string]any{"email": email},
	})

	return api.NewsletterUnsubscribeGet200JSONResponse{
		Success: true,
		Data:    api.Unsubscribed{Email: email, Status: api.UnsubscribedStatus(entities.SubscriberUnsubscribed)},
	}, nil
}
