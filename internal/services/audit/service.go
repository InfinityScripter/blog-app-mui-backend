// Package audit keeps the trail of business actions.
package audit

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	auditrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/audit"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
)

const (
	defaultLimit = 50
	maxLimit     = 100
	writeTimeout = 10 * time.Second
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service writes and reads the audit trail.
type Service interface {
	// Record saves an event in the background. A failure goes to the log and never stops the action.
	Record(ctx context.Context, event entities.AuditEvent)
	GetLogs(ctx context.Context, filter entities.AuditFilter) (Page, error)
	// Wait returns when all background writes are done.
	Wait()
}

// Page is one page of events with the limits that were applied.
type Page struct {
	Logs   []entities.AuditLog
	Total  int
	Limit  int
	Offset int
}

type service struct {
	repository auditrepo.Repository
	logger     *zap.Logger
	writes     sync.WaitGroup
}

// New creates the service.
func New(repository auditrepo.Repository, logger *zap.Logger) Service {
	return &service{repository: repository, logger: logger}
}

func (s *service) Record(ctx context.Context, event entities.AuditEvent) {
	log := newLog(ctx, event)

	s.writes.Go(func() {
		// The request may end before the write.
		background, cancel := context.WithTimeout(context.WithoutCancel(ctx), writeTimeout)
		defer cancel()

		if err := s.repository.CreateLog(background, log); err != nil {
			s.logger.Error("Cannot save an audit event", zap.String("action", event.Action), zap.Error(err))
		}
	})
}

func (s *service) GetLogs(ctx context.Context, filter entities.AuditFilter) (Page, error) {
	if filter.Limit == 0 {
		filter.Limit = defaultLimit
	}

	filter.Limit = min(max(filter.Limit, 1), maxLimit)
	filter.Offset = max(filter.Offset, 0)

	logs, total, err := s.repository.GetLogs(ctx, filter)

	return Page{Logs: logs, Total: total, Limit: filter.Limit, Offset: filter.Offset}, err
}

func (s *service) Wait() {
	s.writes.Wait()
}

func newLog(ctx context.Context, event entities.AuditEvent) entities.AuditLog {
	meta := requestctx.GetMeta(ctx)
	log := entities.AuditLog{
		ID:         uuid.NewString(),
		Action:     event.Action,
		ActorID:    event.ActorID,
		ActorRole:  event.ActorRole,
		TargetType: optional(event.TargetType),
		TargetID:   optional(event.TargetID),
		Metadata:   event.Metadata,
		IP:         optional(meta.IP),
		RequestID:  optional(meta.RequestID),
	}

	if actor := requestctx.Actor(ctx); actor != nil && event.ActorID == nil {
		log.ActorID = &actor.ID
		log.ActorRole = new(string(actor.Role))
	}

	if log.Metadata == nil {
		log.Metadata = map[string]any{}
	}

	return log
}

func optional(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}
