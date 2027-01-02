package dogsmessages_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/dogsmessages"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
)

// lesson is 14:00 of a Saturday in Yekaterinburg.
func lesson() time.Time {
	return time.Date(2027, time.April, 10, 9, 0, 0, 0, time.UTC)
}

func today() time.Time {
	return time.Date(2027, time.April, 9, 10, 0, 0, 0, time.UTC)
}

func newComposer(t *testing.T, options config.Dogs) *dogsmessages.Composer {
	t.Helper()

	options.SiteURL = "https://teacher.dog/"
	options.Timezone = "Asia/Yekaterinburg"

	composer, err := dogsmessages.New(options, zap.NewNop())
	require.NoError(t, err)

	return composer
}

func newBooking(status entities.DogsBookingStatus) entities.DogsBooking {
	return entities.DogsBooking{
		ID:                "b-1",
		ServiceID:         "training",
		Dog:               "Бим",
		Status:            status,
		ClientName:        "Анна",
		ClientPhone:       "+7 900",
		ClientEmail:       new("anna@example.com"),
		ClientAccessToken: "Zk3-_tokenTOKENtoken0123456789abcdefghijklm",
		StartsAt:          lesson(),
		EndsAt:            lesson().Add(90 * time.Minute),
	}
}

func TestLetters(t *testing.T) {
	composer := newComposer(t, config.Dogs{})

	// People write their names themselves, so a name may look like a tag.
	unsafe := newBooking(entities.DogsBookingPending)
	unsafe.ServiceID = "online"
	unsafe.Dog = `<i>Rex & "Max's"</i>`
	unsafe.ClientName = `<b>"O'Neil" & Co</b>`

	short := newBooking(entities.DogsBookingCancelled)
	short.ServiceID = "unknown-service"
	short.Dog = ""
	short.ClientName = "Пётр"

	tests := map[string]struct {
		compose func() (mailer.Letter, error)
		subject string
	}{
		"received": {
			compose: func() (mailer.Letter, error) { return composer.ReceivedLetter(unsafe) },
			subject: "🐾 Заявка получена — суббота, 10 апреля, 14:00",
		},
		"confirmed": {
			compose: func() (mailer.Letter, error) { return composer.StatusLetter(newBooking(entities.DogsBookingConfirmed)) },
			subject: "✅ Занятие подтверждено — суббота, 10 апреля, 14:00",
		},
		"declined": {
			compose: func() (mailer.Letter, error) { return composer.StatusLetter(newBooking(entities.DogsBookingDeclined)) },
			subject: "Время не подошло — занятие суббота, 10 апреля, 14:00",
		},
		"cancelled": {
			compose: func() (mailer.Letter, error) { return composer.StatusLetter(short) },
			subject: "Заявка отменена — занятие суббота, 10 апреля, 14:00",
		},
		"reminder": {
			compose: func() (mailer.Letter, error) {
				return composer.ReminderLetter(newBooking(entities.DogsBookingConfirmed), today())
			},
			subject: "🔔 Напоминание: занятие завтра в 14:00",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			letter, err := test.compose()

			require.NoError(t, err)
			assert.Equal(t, test.subject, letter.Subject)
			assert.Equal(t, "DOG-CITY · Виктория Фролова", letter.SenderName)
			assert.Equal(t, "anna@example.com", letter.To)
			assert.Equal(t, readFile(t, name+".html"), letter.HTML)
			assert.Equal(t, readFile(t, name+".txt"), letter.Text)
		})
	}
}

func TestLetterEscapesUnknownService(t *testing.T) {
	booking := newBooking(entities.DogsBookingPending)
	booking.ServiceID = "<script>"

	letter, err := newComposer(t, config.Dogs{}).ReceivedLetter(booking)

	require.NoError(t, err)
	assert.NotContains(t, letter.HTML, "<script>")
	assert.Contains(t, letter.Text, "Услуга: <script>")
}

func TestReminderTime(t *testing.T) {
	tests := map[string]struct {
		startsAt time.Time
		want     string
	}{
		"today":                       {today().Add(2 * time.Hour), "сегодня в 17:00"},
		"tomorrow in the time zone":   {time.Date(2027, time.April, 9, 19, 0, 0, 0, time.UTC), "завтра в 00:00"},
		"the last minute of tomorrow": {time.Date(2027, time.April, 10, 18, 59, 0, 0, time.UTC), "завтра в 23:59"},
		"later":                       {time.Date(2027, time.December, 31, 19, 5, 0, 0, time.UTC), "суббота, 1 января в 00:05"},
	}

	composer := newComposer(t, config.Dogs{})

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			booking := newBooking(entities.DogsBookingConfirmed)
			booking.StartsAt = test.startsAt

			assert.Equal(t, "Ждём вас "+test.want+" в центре «DOG-CITY» · Бим", composer.ReminderPush(booking, today()).Body)
		})
	}
}

func TestContactsFromConfiguration(t *testing.T) {
	one := newComposer(t, config.Dogs{ContactPhone: "+7 111"}).BotContacts()
	assert.Contains(t, one, "📞 Телефон\n+7 111\n")
	assert.Contains(t, one, "Айболит")

	assert.Equal(t, "Звоните", newComposer(t, config.Dogs{ContactText: "Звоните", ContactPhone: "+7 111"}).BotContacts())
}

// A mistake in the time zone must not stop the service.
func TestUnknownTimeZone(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)

	composer, err := dogsmessages.New(config.Dogs{Timezone: "Mars/Base"}, zap.New(core))

	require.NoError(t, err)
	assert.Equal(t, 1, logs.Len())

	letter, err := composer.StatusLetter(newBooking(entities.DogsBookingConfirmed))

	require.NoError(t, err)
	assert.Contains(t, letter.Subject, "суббота, 10 апреля, 14:00")
}

func readFile(t *testing.T, name string) string {
	t.Helper()

	data, err := os.ReadFile("testdata/" + name)
	require.NoError(t, err)

	return strings.TrimSuffix(string(data), "\n")
}
