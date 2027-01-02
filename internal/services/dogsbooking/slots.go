package dogsbooking

import (
	"context"
	"fmt"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// maxSlotsPerRequest is a whole day of half-hour lessons.
const maxSlotsPerRequest = 48

const (
	messageSlotNotFound = "Slot not found"
	messageWrongPeriod  = "endsAt must be after startsAt"
)

func (s *service) GetAvailableSlots(ctx context.Context, from, to *time.Time) ([]entities.DogsSlot, error) {
	if from == nil {
		from = new(time.Now())
	}

	return s.repository.GetAvailableSlots(ctx, *from, to)
}

func (s *service) GetSlots(ctx context.Context) ([]entities.DogsSlot, error) {
	return s.repository.GetSlots(ctx)
}

func (s *service) CreateSlot(ctx context.Context, period entities.DogsPeriod) (*entities.DogsSlot, error) {
	if !period.EndsAt.After(period.StartsAt) {
		return nil, apperr.BadRequest("endsAt: " + messageWrongPeriod)
	}

	slots, err := s.repository.CreateSlots(ctx, []entities.DogsPeriod{period})
	if err != nil || len(slots) == 0 {
		return nil, err
	}

	return &slots[0], nil
}

func (s *service) CreateSlots(ctx context.Context, periods []entities.DogsPeriod) ([]entities.DogsSlot, error) {
	if len(periods) > maxSlotsPerRequest {
		return nil, apperr.BadRequest("slots: Too many slots in one request")
	}

	for index, period := range periods {
		if !period.EndsAt.After(period.StartsAt) {
			return nil, apperr.BadRequest(fmt.Sprintf("slots.%d.endsAt: %s", index, messageWrongPeriod))
		}
	}

	return s.repository.CreateSlots(ctx, periods)
}

func (s *service) SetSlotActive(ctx context.Context, id string, isActive bool) (entities.DogsSlot, error) {
	slot, err := s.repository.UpdateSlot(ctx, id, isActive)

	return slot, notFound(err, messageSlotNotFound)
}

func (s *service) DeleteSlot(ctx context.Context, id string) error {
	return notFound(s.repository.DeleteSlot(ctx, id), messageSlotNotFound)
}
