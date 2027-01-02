package dogsbooking

import (
	"context"
	"errors"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
)

// minAccessTokenLength separates a broken link from an unknown client.
const minAccessTokenLength = 20

func (s *service) GetClientPortal(
	ctx context.Context,
	accessToken string,
) (entities.DogsClient, []entities.DogsBooking, error) {
	client, err := s.findClient(ctx, accessToken)
	if err != nil {
		return entities.DogsClient{}, nil, err
	}

	bookings, err := s.repository.GetClientBookings(ctx, client.ID)

	return client, bookings, err
}

func (s *service) CancelClientBooking(ctx context.Context, accessToken, bookingID string) (entities.DogsBooking, error) {
	client, err := s.findClient(ctx, accessToken)
	if err != nil {
		return entities.DogsBooking{}, err
	}

	booking, err := s.repository.CancelBooking(ctx, bookingID, client.ID)
	if err == nil {
		s.notifier.BookingCancelled(ctx, booking)

		return booking, nil
	}

	if !errors.Is(err, repositories.ErrNotFound) {
		return entities.DogsBooking{}, err
	}

	booking, err = s.repository.GetBooking(ctx, bookingID)
	// A booking of another client looks like a missing one.
	if errors.Is(err, repositories.ErrNotFound) || err == nil && booking.ClientID != client.ID {
		return entities.DogsBooking{}, apperr.NotFound(messageBookingNotFound)
	}

	if err != nil {
		return entities.DogsBooking{}, err
	}

	return entities.DogsBooking{}, apperr.Conflict("Only an active request can be cancelled")
}

func (s *service) Subscribe(ctx context.Context, accessToken string, subscription entities.DogsPushSubscription) error {
	client, err := s.findClient(ctx, accessToken)
	if err != nil {
		return err
	}

	return s.repository.SaveSubscription(ctx, client.ID, subscription)
}

func (s *service) Unsubscribe(ctx context.Context, accessToken, endpoint string) error {
	return s.repository.DeleteClientSubscription(ctx, accessToken, endpoint)
}

func (s *service) findClient(ctx context.Context, accessToken string) (entities.DogsClient, error) {
	// People copy the personal link together with spaces.
	accessToken = strings.TrimSpace(accessToken)
	if len(accessToken) < minAccessTokenLength {
		return entities.DogsClient{}, apperr.BadRequest("token: Too short")
	}

	client, err := s.repository.GetClientByToken(ctx, accessToken)

	return client, notFound(err, "Client not found")
}
