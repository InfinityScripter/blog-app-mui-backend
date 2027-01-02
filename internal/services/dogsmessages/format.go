package dogsmessages

import (
	"fmt"
	"time"
)

// date returns "суббота, 6 июля".
func (c *Composer) date(moment time.Time) string {
	weekdays := [...]string{"воскресенье", "понедельник", "вторник", "среда", "четверг", "пятница", "суббота"}
	months := [...]string{
		"января", "февраля", "марта", "апреля", "мая", "июня",
		"июля", "августа", "сентября", "октября", "ноября", "декабря",
	}
	local := moment.In(c.location)

	return fmt.Sprintf("%s, %d %s", weekdays[local.Weekday()], local.Day(), months[local.Month()-1])
}

// clock returns "10:00".
func (c *Composer) clock(moment time.Time) string {
	return moment.In(c.location).Format("15:04")
}

// dateTime returns "суббота, 6 июля в 10:00".
func (c *Composer) dateTime(moment time.Time) string {
	return c.date(moment) + " в " + c.clock(moment)
}

// soon returns "завтра в 10:00", or the full date when the moment is neither today nor tomorrow.
func (c *Composer) soon(moment, now time.Time) string {
	day := moment.In(c.location).Format(time.DateOnly)
	today := now.In(c.location)

	switch day {
	case today.Format(time.DateOnly):
		return "сегодня в " + c.clock(moment)
	case today.AddDate(0, 0, 1).Format(time.DateOnly):
		return "завтра в " + c.clock(moment)
	default:
		return c.dateTime(moment)
	}
}

// serviceTitle returns the name of a service from the booking form. An unknown service keeps its id.
func serviceTitle(id string) string {
	switch id {
	case "training":
		return "Дрессировка собак"
	case "correction":
		return "Коррекция поведения"
	case "zoopsychology":
		return "Зоопсихология"
	case "online":
		return "Онлайн-сопровождение"
	default:
		return id
	}
}
