package dogs

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/get_available_slots.sql
	getAvailableSlotsQuery string
	//go:embed queries/get_slots.sql
	getSlotsQuery string
	//go:embed queries/create_slots.sql
	createSlotsQuery string
	//go:embed queries/update_slot.sql
	updateSlotQuery string
	//go:embed queries/delete_slot.sql
	deleteSlotQuery string
)

func (r *repository) GetAvailableSlots(ctx context.Context, from time.Time, to *time.Time) ([]entities.DogsSlot, error) {
	slots, err := postgres.Select[entities.DogsSlot](ctx, r.db, getAvailableSlotsQuery, pgx.NamedArgs{"from": from, "to": to})
	if err != nil {
		return nil, fmt.Errorf("dogs repository: get available slots: %w", err)
	}

	return slots, nil
}

func (r *repository) GetSlots(ctx context.Context) ([]entities.DogsSlot, error) {
	slots, err := postgres.Select[entities.DogsSlot](ctx, r.db, getSlotsQuery, nil)
	if err != nil {
		return nil, fmt.Errorf("dogs repository: get slots: %w", err)
	}

	return slots, nil
}

func (r *repository) CreateSlots(ctx context.Context, periods []entities.DogsPeriod) ([]entities.DogsSlot, error) {
	ids := make([]string, 0, len(periods))
	starts := make([]time.Time, 0, len(periods))
	ends := make([]time.Time, 0, len(periods))

	for _, period := range periods {
		ids = append(ids, uuid.NewString())
		starts = append(starts, period.StartsAt)
		ends = append(ends, period.EndsAt)
	}

	slots, err := postgres.Select[entities.DogsSlot](ctx, r.db, createSlotsQuery, pgx.NamedArgs{
		"ids":       ids,
		"starts_at": starts,
		"ends_at":   ends,
	})
	if err != nil {
		return nil, fmt.Errorf("dogs repository: create slots: %w", err)
	}

	return slots, nil
}

func (r *repository) UpdateSlot(ctx context.Context, id string, isActive bool) (entities.DogsSlot, error) {
	slot, err := postgres.Get[entities.DogsSlot](ctx, r.db, updateSlotQuery, pgx.NamedArgs{"id": id, "is_active": isActive})
	if err != nil {
		return entities.DogsSlot{}, fmt.Errorf("dogs repository: update slot: %w", err)
	}

	return slot, nil
}

func (r *repository) DeleteSlot(ctx context.Context, id string) error {
	return r.deleteOne(ctx, "delete slot", deleteSlotQuery, id)
}

// deleteOne runs a query that deletes the row with this id.
func (r *repository) deleteOne(ctx context.Context, action, query, id string) error {
	deleted, err := postgres.Exec(ctx, r.db, query, pgx.NamedArgs{"id": id})
	if err == nil && deleted == 0 {
		err = repositories.ErrNotFound
	}

	if err != nil {
		return fmt.Errorf("dogs repository: %s: %w", action, err)
	}

	return nil
}
