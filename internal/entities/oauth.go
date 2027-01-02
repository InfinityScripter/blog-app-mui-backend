package entities

// OAuthProvider is a service that confirms who the person is.
type OAuthProvider string

// Providers of the sign-in page.
const (
	OAuthGoogle OAuthProvider = "google"
	OAuthYandex OAuthProvider = "yandex"
)

// OAuthProfile is what a provider tells about the person. The JSON form is a part of the consent token.
type OAuthProfile struct {
	Provider       OAuthProvider `json:"provider"`
	ProviderUserID string        `json:"providerUserId"`
	Email          string        `json:"email"`
	Name           string        `json:"name"`
	AvatarURL      *string       `json:"avatarURL"`
}
