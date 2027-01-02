package newsletter

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/newsletter"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	newsletterservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/newsletter"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/workers"
)

// NewsletterSendPostHandler sends the digest.
type NewsletterSendPostHandler struct {
	newsletterService newsletterservice.Service
	auditService      auditservice.Service
	workers           *workers.Pool
}

// NewNewsletterSendPostHandler creates the handler.
func NewNewsletterSendPostHandler(
	newsletterService newsletterservice.Service,
	auditService auditservice.Service,
	pool *workers.Pool,
) *NewsletterSendPostHandler {
	return &NewsletterSendPostHandler{newsletterService: newsletterService, auditService: auditService, workers: pool}
}

// Process handles POST /api/newsletter/send.
func (h *NewsletterSendPostHandler) Process(
	ctx context.Context,
	request api.NewsletterSendPostRequestObject,
) (api.NewsletterSendPostResponseObject, error) {
	// A digest that stops in the middle is sent again from the beginning, so the service does not stop before its end.
	defer h.workers.Hold()()

	delivery, err := h.newsletterService.SendDigest(ctx, newsletterservice.Digest{
		Subject: strings.TrimSpace(request.Body.Subject),
		HTML:    strings.TrimSpace(request.Body.Html),
	})
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "newsletter.sent",
		TargetType: "newsletter",
		Metadata:   map[string]any{"sent": delivery.Sent, "failed": delivery.Failed},
	})

	return api.NewsletterSendPost200JSONResponse{
		Success: true,
		Data:    api.SentDigest{Sent: delivery.Sent, Failed: delivery.Failed},
	}, nil
}
