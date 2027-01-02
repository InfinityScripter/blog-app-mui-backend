package entities

import (
	"time"
)

// SubscriberStatus says whether a person gets the newsletter.
type SubscriberStatus string

// Statuses from the subscribers table.
const (
	SubscriberPending      SubscriberStatus = "pending"
	SubscriberConfirmed    SubscriberStatus = "confirmed"
	SubscriberUnsubscribed SubscriberStatus = "unsubscribed"
)

// Subscriber is an address of the newsletter without its secret tokens.
type Subscriber struct {
	ID          string           `db:"id"`
	Email       string           `db:"email"`
	Status      SubscriberStatus `db:"status"`
	CreatedAt   time.Time        `db:"created_at"`
	ConfirmedAt *time.Time       `db:"confirmed_at"`
}

// SubscriptionRequest is what the service saves when a person asks for the newsletter.
type SubscriptionRequest struct {
	ID               string
	Email            string
	ConfirmToken     string
	ConfirmExpiresAt time.Time
	UnsubscribeToken string
	ConsentVersion   string
}

// DigestRecipient is a confirmed subscriber. The token is nil in rows that have no personal link.
type DigestRecipient struct {
	ID               string  `db:"id"`
	Email            string  `db:"email"`
	UnsubscribeToken *string `db:"unsubscribe_token"`
}
