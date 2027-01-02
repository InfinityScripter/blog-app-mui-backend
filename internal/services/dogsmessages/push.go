package dogsmessages

import (
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// Push is a browser notification. The service worker of the site reads this JSON.
type Push struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// URL opens after a click.
	URL string `json:"url"`
}

// StatusPush tells the client about the new status of the booking.
func (c *Composer) StatusPush(booking entities.DogsBooking) Push {
	return c.push(booking, pushTitle(booking.Status), c.dateTime(booking.StartsAt))
}

// ReminderPush reminds the client about a lesson that starts soon.
func (c *Composer) ReminderPush(booking entities.DogsBooking, now time.Time) Push {
	return c.push(booking, "🔔 Скоро занятие", "Ждём вас "+c.soon(booking.StartsAt, now)+" в центре «DOG-CITY»")
}

func (c *Composer) push(booking entities.DogsBooking, title, body string) Push {
	if booking.Dog != "" {
		body += " · " + booking.Dog
	}

	return Push{Title: title, Body: body, URL: c.portalURL(booking.ClientAccessToken)}
}

func pushTitle(status entities.DogsBookingStatus) string {
	switch status {
	case entities.DogsBookingConfirmed:
		return "✅ Заявка подтверждена"
	case entities.DogsBookingDeclined:
		return "❌ Заявку отклонили"
	case entities.DogsBookingCancelled:
		return "ℹ️ Заявка отменена"
	default:
		return "ℹ️ Статус заявки обновлён"
	}
}
