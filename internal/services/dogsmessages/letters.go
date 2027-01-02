package dogsmessages

import (
	"fmt"
	"net/url"
	"strings"
	"text/template"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const (
	senderName = "DOG-CITY · Виктория Фролова"
	// calendarLayout is UTC, so a calendar shows the lesson in the time zone of its owner.
	calendarLayout = "20060102T150405Z"
	calendarTitle  = "Занятие с кинологом — DOG-CITY"
	calendarPlace  = "Ноябрьск, ул. Молодёжная, 4 — центр «DOG-CITY»"
)

// letter is the data of the letter templates.
type letter struct {
	// Preheader is the line that mail programs show next to the subject.
	Preheader string
	Title     string
	Lead      string
	Chip      chip
	Rows      []row
	PortalURL string
	// Calendar is nil when there is nothing to add to a calendar yet.
	Calendar *calendarLinks
	Outro    string
}

// chip is the coloured status above the title.
type chip struct {
	Text       string
	Background string
	Ink        string
}

type row struct {
	Label string
	Value string
}

type calendarLinks struct {
	Google string
	// File is an .ics file that the site makes. Apple Calendar and Outlook open it.
	File string
}

// ReceivedLetter tells the client that the booking waits for the trainer.
func (c *Composer) ReceivedLetter(booking entities.DogsBooking) (mailer.Letter, error) {
	when := c.date(booking.StartsAt) + ", " + c.clock(booking.StartsAt)

	return c.render(booking, "🐾 Заявка получена — "+when, letter{
		Preheader: fmt.Sprintf("Мы получили вашу заявку на %s. Подтвердим и напомним о занятии.", when),
		Title:     "Заявка получена",
		Lead: fmt.Sprintf(
			"Здравствуйте, %s! Мы получили вашу заявку и скоро свяжемся с вами, чтобы подтвердить занятие.",
			booking.ClientName,
		),
		Chip:  statusChip(entities.DogsBookingPending),
		Outro: "Статус заявки всегда виден в личном кабинете — там же можно отменить запись, если планы изменятся.",
	})
}

// StatusLetter tells the client about the new status of the booking.
func (c *Composer) StatusLetter(booking entities.DogsBooking) (mailer.Letter, error) {
	when := c.date(booking.StartsAt) + ", " + c.clock(booking.StartsAt)
	content := letter{Chip: statusChip(booking.Status)}
	content.Preheader = fmt.Sprintf("%s: занятие %s.", content.Chip.Text, when)
	subject := fmt.Sprintf("%s — занятие %s", content.Chip.Text, when)

	switch booking.Status {
	case entities.DogsBookingConfirmed:
		subject = "✅ Занятие подтверждено — " + when
		content.Title = "Занятие подтверждено 🎉"
		content.Lead = booking.ClientName + ", всё в силе — ждём вас на занятии! Ниже детали встречи."
		content.Calendar = c.calendarLinks(booking)
	case entities.DogsBookingDeclined:
		content.Title = "Не получилось подтвердить время"
		content.Lead = booking.ClientName +
			", к сожалению, это время занято. Напишите или позвоните нам — вместе подберём другое."
		content.Outro = "Позвоните нам — " + contactPhone + " — или выберите другое время в пару кликов."
	case entities.DogsBookingCancelled:
		content.Title = "Заявка отменена"
		content.Lead = booking.ClientName +
			", заявка отменена. Если это ошибка или планы изменились — запишитесь заново, это быстро."
	case entities.DogsBookingPending:
		content.Title = "Статус заявки обновлён"
		content.Lead = booking.ClientName + ", ваша заявка снова ожидает подтверждения. Мы скоро с вами свяжемся."
	}

	return c.render(booking, subject, content)
}

// ReminderLetter reminds the client about a lesson that starts soon.
func (c *Composer) ReminderLetter(booking entities.DogsBooking, now time.Time) (mailer.Letter, error) {
	when := c.soon(booking.StartsAt, now)

	return c.render(booking, "🔔 Напоминание: занятие "+when, letter{
		Preheader: fmt.Sprintf("Ждём вас %s. Адрес и детали внутри.", when),
		Title:     "Скоро занятие!",
		Lead:      fmt.Sprintf("%s, напоминаем: ваше занятие %s. Ждём вас в центре «DOG-CITY».", booking.ClientName, when),
		Chip:      statusChip(entities.DogsBookingConfirmed),
		Calendar:  c.calendarLinks(booking),
		Outro:     "Если не получается прийти — отмените запись в кабинете или позвоните: " + contactPhone + ".",
	})
}

// render adds the parts that all letters have and runs both templates.
func (c *Composer) render(booking entities.DogsBooking, subject string, content letter) (mailer.Letter, error) {
	content.PortalURL = c.portalURL(booking.ClientAccessToken)
	content.Rows = []row{
		{Label: "Дата", Value: c.date(booking.StartsAt)},
		{Label: "Время", Value: c.clock(booking.StartsAt)},
		{Label: "Услуга", Value: serviceTitle(booking.ServiceID)},
	}

	if booking.Dog != "" {
		content.Rows = append(content.Rows, row{Label: "Собака", Value: booking.Dog})
	}

	html, err := execute(c.html, content)
	if err != nil {
		return mailer.Letter{}, err
	}

	text, err := execute(c.text, content)
	if err != nil {
		return mailer.Letter{}, err
	}

	return mailer.Letter{
		SenderName: senderName,
		To:         utils.Value(booking.ClientEmail),
		Subject:    subject,
		HTML:       html,
		Text:       text,
	}, nil
}

func (c *Composer) calendarLinks(booking entities.DogsBooking) *calendarLinks {
	dates := booking.StartsAt.UTC().Format(calendarLayout) + "/" + booking.EndsAt.UTC().Format(calendarLayout)
	details := "Кинолог Виктория Фролова. Ваши заявки: " + c.portalURL(booking.ClientAccessToken)

	return &calendarLinks{
		Google: "https://calendar.google.com/calendar/render?action=TEMPLATE" +
			"&text=" + url.QueryEscape(calendarTitle) +
			"&dates=" + url.QueryEscape(dates) +
			"&details=" + url.QueryEscape(details) +
			"&location=" + url.QueryEscape(calendarPlace),
		File: fmt.Sprintf("%s/api/calendar/%s/%s", c.siteURL, booking.ClientAccessToken, booking.ID),
	}
}

func statusChip(status entities.DogsBookingStatus) chip {
	switch status {
	case entities.DogsBookingConfirmed:
		return chip{Text: "Занятие подтверждено", Background: "#e8efdf", Ink: "#345929"}
	case entities.DogsBookingDeclined:
		return chip{Text: "Время не подошло", Background: "#f7e3df", Ink: "#a24236"}
	case entities.DogsBookingCancelled:
		return chip{Text: "Заявка отменена", Background: "#ece9e0", Ink: "#5d6355"}
	default:
		return chip{Text: "Ожидает подтверждения", Background: "#f7edd6", Ink: "#8a6d1d"}
	}
}

func execute(source *template.Template, content letter) (string, error) {
	var result strings.Builder

	if err := source.Execute(&result, content); err != nil {
		return "", fmt.Errorf("dogs messages: %w", err)
	}

	return strings.TrimSpace(result.String()), nil
}
