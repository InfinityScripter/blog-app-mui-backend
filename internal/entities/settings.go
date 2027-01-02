package entities

// Flag is the key of a feature flag in the app_settings table.
type Flag string

// Flags that the API knows.
const (
	FlagPdCollection        Flag = "pdCollection"
	FlagDogsBooking         Flag = "dogsBooking"
	FlagAutoPublishReleases Flag = "autoPublishReleases"
	FlagAutoPublishNews     Flag = "autoPublishNews"
	FlagAutoPublishTimeline Flag = "autoPublishTimeline"
	FlagAutoPublishChannels Flag = "autoPublishChannels"
)

// AllFlags returns every flag in the order of the API.
func AllFlags() []Flag {
	return []Flag{
		FlagPdCollection,
		FlagDogsBooking,
		FlagAutoPublishReleases,
		FlagAutoPublishNews,
		FlagAutoPublishTimeline,
		FlagAutoPublishChannels,
	}
}
