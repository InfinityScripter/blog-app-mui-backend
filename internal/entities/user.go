package entities

import (
	"time"
)

// PersonalDataConsentVersion is the date of the current text about personal data. The site shows the same text,
// and the specs accept only this version.
const PersonalDataConsentVersion = "2026-07-22"

// User is an account of the blog with every column of the table.
type User struct {
	ID                         string     `db:"id"`
	Name                       string     `db:"name"`
	Email                      string     `db:"email"`
	PasswordHash               *string    `db:"password_hash"`
	GoogleID                   *string    `db:"google_id"`
	YandexID                   *string    `db:"yandex_id"`
	AvatarURL                  *string    `db:"avatar_url"`
	IsEmailVerified            bool       `db:"is_email_verified"`
	EmailVerificationCode      *string    `db:"email_verification_code"`
	EmailVerificationExpires   *time.Time `db:"email_verification_expires"`
	PasswordResetCode          *string    `db:"password_reset_code"`
	PasswordResetExpires       *time.Time `db:"password_reset_expires"`
	LastLogin                  *time.Time `db:"last_login"`
	FailedLoginAttempts        int        `db:"failed_login_attempts"`
	IsLocked                   bool       `db:"is_locked"`
	Role                       Role       `db:"role"`
	PersonalDataConsentAt      *time.Time `db:"personal_data_consent_at"`
	PersonalDataConsentVersion *string    `db:"personal_data_consent_version"`
	CreatedAt                  time.Time  `db:"created_at"`
	UpdatedAt                  time.Time  `db:"updated_at"`
}

// HasCurrentConsent reports whether the person agreed to the current text about personal data.
func (u *User) HasCurrentConsent() bool {
	return u.PersonalDataConsentAt != nil &&
		u.PersonalDataConsentVersion != nil && *u.PersonalDataConsentVersion == PersonalDataConsentVersion
}
