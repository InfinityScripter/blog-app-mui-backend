package dogsmessages

import (
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/clients/telegram"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// Answers of the bot that do not depend on the client.
const (
	BotGreeting = "Здравствуйте! Здесь можно записаться на занятие к кинологу и посмотреть свои заявки."
	BotNoClient = "Я пока не нашла привязанных заявок. Создайте первую заявку на сайте, " +
		"затем откройте личную ссылку из заявки."
	BotPortalIsPrivate = "Личная ссылка на заявки приходит в личные сообщения — напишите мне."
	BotLinkIsPrivate   = "Привязать Telegram можно только в личном чате со мной — напишите мне напрямую."
	BotLinkFailed      = "Не получилось привязать Telegram: ссылка устарела или неверна. " +
		"Откройте свежую личную ссылку из вашей заявки на сайте."
	BotLinked = "Готово, Telegram привязан! Здесь будут приходить подтверждения и напоминания о занятиях."
)

// BotContacts tells where the trainer is.
func (c *Composer) BotContacts() string {
	return c.contacts
}

// BotPortal gives the client the link to the personal page.
func (c *Composer) BotPortal(accessToken string) string {
	return "Ваши заявки: " + c.portalURL(accessToken)
}

// BotMenu returns the buttons under an answer. Without a token "Мои заявки" opens the booking form.
func (c *Composer) BotMenu(accessToken string) []telegram.Button {
	bookings := c.siteURL + "/booking"
	if accessToken != "" {
		bookings = c.portalURL(accessToken)
	}

	return []telegram.Button{
		{Text: "Записаться", URL: c.siteURL + "/booking?source=telegram"},
		{Text: "Мои заявки", URL: bookings},
		{Text: "Контакты", URL: c.siteURL + "/#location"},
	}
}

// OwnerNewBooking tells the trainer about a new booking.
func (c *Composer) OwnerNewBooking(booking entities.DogsBooking) string {
	dog := booking.Dog
	if dog == "" {
		dog = "не указано"
	}

	lines := []string{
		"🐾 Новая заявка на занятие",
		"",
		"Когда: " + c.dateTime(booking.StartsAt),
		"Услуга: " + serviceTitle(booking.ServiceID),
		"Клиент: " + booking.ClientName,
		"Телефон: " + booking.ClientPhone,
		"Собака: " + dog,
	}

	if booking.Comment != "" {
		lines = append(lines, "Комментарий: "+booking.Comment)
	}

	return joinLines(append(lines, "", "Подтвердить в админке: "+c.adminURL())...)
}

// OwnerBookingCancelled tells the trainer that the client does not come.
func (c *Composer) OwnerBookingCancelled(booking entities.DogsBooking) string {
	return joinLines(
		"↩️ Клиент отменил заявку",
		"",
		"Когда было: "+c.dateTime(booking.StartsAt),
		"Клиент: "+booking.ClientName,
		"Телефон: "+booking.ClientPhone,
		"",
		"Слот снова свободен. Админка: "+c.adminURL(),
	)
}

// ClientReceived tells the client that the booking waits for the trainer.
func (c *Composer) ClientReceived(booking entities.DogsBooking) string {
	lines := append([]string{"🐾 Заявка получена — ждёт подтверждения.", ""}, c.lesson(booking)...)

	return joinLines(append(lines, "Подтверждение придёт сюда же.")...)
}

// ClientStatus tells the client about the new status of the booking.
func (c *Composer) ClientStatus(booking entities.DogsBooking) string {
	lines := append([]string{statusMessage(booking.Status), ""}, c.lesson(booking)...)

	return joinLines(append(lines, "Все ваши заявки: "+c.portalURL(booking.ClientAccessToken))...)
}

// ClientReminder reminds the client about a lesson that starts soon.
func (c *Composer) ClientReminder(booking entities.DogsBooking, now time.Time) string {
	return joinLines(
		"🔔 Напоминание: занятие "+c.soon(booking.StartsAt, now)+". Ждём вас!",
		"",
		c.contacts,
		"",
		"Ваши заявки: "+c.portalURL(booking.ClientAccessToken),
	)
}

func (c *Composer) lesson(booking entities.DogsBooking) []string {
	lines := []string{"Когда: " + c.dateTime(booking.StartsAt)}
	if booking.Dog != "" {
		lines = append(lines, "Собака: "+booking.Dog)
	}

	return lines
}

func (c *Composer) adminURL() string {
	return c.siteURL + "/admin"
}

func statusMessage(status entities.DogsBookingStatus) string {
	switch status {
	case entities.DogsBookingConfirmed:
		return "✅ Ваша заявка подтверждена. Ждём вас на занятии!"
	case entities.DogsBookingDeclined:
		return "❌ К сожалению, заявку пришлось отклонить. Напишите нам, подберём другое время."
	case entities.DogsBookingCancelled:
		return "ℹ️ Ваша заявка отменена."
	default:
		return "ℹ️ Статус заявки обновлён: ожидает подтверждения."
	}
}

func joinLines(lines ...string) string {
	return strings.Join(lines, "\n")
}
