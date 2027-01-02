package newsletter

import (
	"context"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/newsletter"
	auditservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/audit"
	newsletterservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/newsletter"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// NewsletterConfirmGetHandler confirms a subscription.
type NewsletterConfirmGetHandler struct {
	newsletterService newsletterservice.Service
	auditService      auditservice.Service
}

// NewNewsletterConfirmGetHandler creates the handler.
func NewNewsletterConfirmGetHandler(
	newsletterService newsletterservice.Service,
	auditService auditservice.Service,
) *NewsletterConfirmGetHandler {
	return &NewsletterConfirmGetHandler{newsletterService: newsletterService, auditService: auditService}
}

// Process handles GET /api/newsletter/confirm.
func (h *NewsletterConfirmGetHandler) Process(
	ctx context.Context,
	request api.NewsletterConfirmGetRequestObject,
) (api.NewsletterConfirmGetResponseObject, error) {
	token, err := readToken(request.Params.Token)
	if err != nil {
		return nil, err
	}

	subscriber, err := h.newsletterService.Confirm(ctx, token)
	if err != nil {
		return nil, err
	}

	h.auditService.Record(ctx, entities.AuditEvent{
		Action:     "newsletter.confirmed",
		TargetType: targetTypeSubscriber,
		TargetID:   subscriber.ID,
		Metadata:   map[string]any{"email": subscriber.Email},
	})

	return api.NewsletterConfirmGet200JSONResponse{
		Success: true,
		Data:    api.SubscriberData{Subscriber: newSubscriber(subscriber)},
	}, nil
}

func readToken(param *string) (string, error) {
	token := strings.TrimSpace(utils.Value(param))
	if token == "" {
		return "", apperr.BadRequest("token: is required")
	}

	return token, nil
}
