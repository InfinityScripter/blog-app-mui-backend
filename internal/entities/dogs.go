package entities

import (
	"time"
)

// DogsBookingStatus is the state of a booking on teacher.dog.
type DogsBookingStatus string

// Statuses from the dogs_booking_requests table. A pending or confirmed booking occupies its slot.
const (
	DogsBookingPending   DogsBookingStatus = "pending"
	DogsBookingConfirmed DogsBookingStatus = "confirmed"
	DogsBookingDeclined  DogsBookingStatus = "declined"
	DogsBookingCancelled DogsBookingStatus = "cancelled"
)

// DogsBookingSource says where the client opened the booking form.
type DogsBookingSource string

// Sources from the dogs_booking_requests table.
const (
	DogsBookingFromSite     DogsBookingSource = "site"
	DogsBookingFromTelegram DogsBookingSource = "telegram"
)

// DogsPeriod is the time of a lesson.
type DogsPeriod struct {
	StartsAt time.Time
	EndsAt   time.Time
}

// DogsSlot is the time that the trainer offers.
type DogsSlot struct {
	ID        string    `db:"id"`
	StartsAt  time.Time `db:"starts_at"`
	EndsAt    time.Time `db:"ends_at"`
	IsActive  bool      `db:"is_active"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// DogsClient is a person who books lessons. One person may be several clients, even with one phone number:
// a booking joins an existing client only when it has both the access token and the phone of this client.
type DogsClient struct {
	ID    string  `db:"id"`
	Name  string  `db:"name"`
	Phone string  `db:"phone"`
	Email *string `db:"email"`
	// AccessToken opens the personal page without a password. Send it only to the client.
	AccessToken    string    `db:"access_token"`
	TelegramUserID *string   `db:"telegram_user_id"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

// DogsBooking is a booking together with its client and slot.
type DogsBooking struct {
	ID                   string            `db:"id"`
	ServiceID            string            `db:"service_id"`
	Dog                  string            `db:"dog"`
	Comment              string            `db:"comment"`
	Status               DogsBookingStatus `db:"status"`
	Source               DogsBookingSource `db:"source"`
	CreatedAt            time.Time         `db:"created_at"`
	UpdatedAt            time.Time         `db:"updated_at"`
	ClientID             string            `db:"client_id"`
	ClientName           string            `db:"client_name"`
	ClientPhone          string            `db:"client_phone"`
	ClientEmail          *string           `db:"client_email"`
	ClientAccessToken    string            `db:"client_access_token"`
	ClientTelegramUserID *string           `db:"client_telegram_user_id"`
	SlotID               string            `db:"slot_id"`
	StartsAt             time.Time         `db:"starts_at"`
	EndsAt               time.Time         `db:"ends_at"`
}

// NewDogsBooking is what a visitor sends with the booking form.
type NewDogsBooking struct {
	Name  string
	Phone string
	// PhoneNormalized is the same for all ways to write one number.
	PhoneNormalized string
	// AccessToken is what the browser of the visitor remembers from an earlier booking. It may be empty or unknown.
	AccessToken string
	// NewAccessToken is for a new client. A known client keeps the old one.
	NewAccessToken string
	// Email is nil when the visitor did not leave it.
	Email     *string
	Dog       string
	Comment   string
	ServiceID string
	SlotID    string
	Source    DogsBookingSource
	// ConsentVersion is the version of the privacy policy that the visitor accepted.
	ConsentVersion string
}

// DogsPushSubscription is a browser that wants notifications.
type DogsPushSubscription struct {
	Endpoint string `db:"endpoint"`
	// P256dh and Auth are the keys of the browser for the encryption of messages.
	P256dh string `db:"p256dh"`
	Auth   string `db:"auth"`
}
