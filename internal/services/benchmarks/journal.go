package benchmarks

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const (
	// alertAfter is how long the owner may not know that the checks fail or do not run.
	alertAfter = 3 * time.Hour
	// alertPause keeps a long outage from filling the chat.
	alertPause = 6 * time.Hour

	alertFailed = "Замеры моделей. Три часа или больше без успешной проверки. Проверьте журнал в админке."
	alertGap    = "Замеры моделей. Между проверками прошло больше трёх часов. Проверьте расписание."
)

// record writes the check to the journal and warns the owner when the journal looks bad.
func (s *service) record(ctx context.Context, attempt entities.BenchmarkAttempt) error {
	if err := s.repository.CreateAttempt(ctx, attempt); err != nil {
		return err
	}

	if !s.alerts.IsConfigured() {
		return nil
	}

	attempts, err := s.repository.GetAttempts(ctx)
	if err != nil {
		return err
	}

	text := warning(attempts, time.Now())
	if text == "" {
		return nil
	}

	if err = s.alerts.Send(ctx, text); err != nil {
		s.logger.Error("Cannot send a warning about measurements", zap.Error(err))

		return nil
	}

	return s.repository.SaveAlert(ctx, attempt.CheckedAt, time.Now())
}

// warning returns the text for the owner, or an empty text when everything is fine. The newest attempt is the first.
func warning(attempts []entities.BenchmarkAttempt, now time.Time) string {
	if len(attempts) < 2 {
		return ""
	}

	for _, attempt := range attempts {
		if attempt.AlertedAt != nil && now.Sub(*attempt.AlertedAt) < alertPause {
			return ""
		}
	}

	latest := attempts[0].CheckedAt
	// Without a success in the journal the trouble began not later than its oldest row.
	healthy := attempts[len(attempts)-1].CheckedAt

	for _, attempt := range attempts {
		if attempt.Status != entities.AttemptFailed {
			healthy = attempt.CheckedAt

			break
		}
	}

	switch {
	case latest.Sub(healthy) >= alertAfter:
		return alertFailed
	case latest.Sub(attempts[1].CheckedAt) > alertAfter:
		return alertGap
	default:
		return ""
	}
}
