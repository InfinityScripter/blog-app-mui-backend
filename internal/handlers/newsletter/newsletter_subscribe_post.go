// Package newsletter answers requests about the newsletter.
package newsletter

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/newsletter"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	newsletterservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/newsletter"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

const targetTypeSubscriber = "subscriber"

// NewsletterSubscribePostHandler starts a subscription.
type NewsletterSubscribePostHandler struct {
	newsletterService newsletterservice.Service
	auditService      auditservice.Service
}

// NewNewsletterSubscribePostHandler creates the handler.
func NewNewsletterSubscribePostHandler(
	newsletterService newsletterservice.Service,
	auditService auditservice.Service,
) *NewsletterSubscribePostHandler {
	return &NewsletterSubscribePostHandler{newsletterService: newsletterService, auditService: auditService}
}

// Process handles POST /api/newsletter/subscribe.
func (h *NewsletterSubscribePostHandler) Process(
	ctx context.Context,
	request api.NewsletterSubscribePostRequestObject,
) (api.NewsletterSubscribePostResponseObject, error) {
	email := strings.TrimSpace(request.Body.Email)

	subscriber, err := h.newsletterService.Subscribe(ctx, email, string(request.Body.PersonalDataConsentVersion))
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "newsletter.subscribed",
		TargetType: targetTypeSubscriber,
		TargetID:   subscriber.ID,
		Metadata:   map[string]any{"email": email},
	})

	return api.NewsletterSubscribePost201JSONResponse{
		Success: true,
		Data:    api.SubscriberData{Subscriber: newSubscriber(subscriber)},
	}, nil
}

func newSubscriber(subscriber entities.Subscriber) api.Subscriber {
	return api.Subscriber{
		Id:          subscriber.ID,
		Email:       subscriber.Email,
		Status:      api.SubscriberStatus(subscriber.Status),
		CreatedAt:   timestamp.New(subscriber.CreatedAt),
		ConfirmedAt: timestamp.NewPtr(subscriber.ConfirmedAt),
	}
}
