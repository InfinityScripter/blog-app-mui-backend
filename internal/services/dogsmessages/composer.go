// Package dogsmessages writes everything that teacher.dog says to people: letters, Telegram messages and browser notifications.
package dogsmessages

import (
	"cmp"
	_ "embed"
	"fmt"
	"strings"
	"text/template"
	"time"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
)

// The contacts of the trainer. The letter templates repeat the phone and the map link.
const (
	contactPhone    = "+7 922 254 14 87"
	contactAddress  = "Ноябрьск, ул. Молодёжная, 4 (ближнее СМП), центр DOG-CITY"
	contactLandmark = "Следующее здание после ветклиники «Айболит»"
	contactMapsLink = "https://yandex.ru/maps/11231/noyabrsk/house/molodyozhnaya_ulitsa_4/" +
		"Y0wYcgZkTEQGQFhpfX10c3xnYQ==/?ll=75.414861%2C63.151911&z=17"
)

var (
	//go:embed templates/letter.html.tmpl
	letterHTML string
	//go:embed templates/letter.txt.tmpl
	letterText string
)

// Composer writes messages in Russian with dates in the time zone of the trainer.
type Composer struct {
	siteURL  string
	contacts string
	location *time.Location
	html     *template.Template
	text     *template.Template
}

// New creates the composer.
func New(options config.Dogs, logger *zap.Logger) (*Composer, error) {
	// html/template rewrites addresses and inline styles, and mail programs are picky about both.
	// So the template escapes the text of users itself.
	escaper := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

	html, err := template.New("letter.html").Funcs(template.FuncMap{"escape": escaper.Replace}).Parse(letterHTML)
	if err != nil {
		return nil, fmt.Errorf("dogs messages: %w", err)
	}

	text, err := template.New("letter.txt").Parse(letterText)
	if err != nil {
		return nil, fmt.Errorf("dogs messages: %w", err)
	}

	return &Composer{
		siteURL:  strings.TrimRight(options.SiteURL, "/"),
		contacts: contacts(options),
		location: location(options.Timezone, logger),
		html:     html,
		text:     text,
	}, nil
}

// location falls back to the city of the trainer. The blog runs in the same process, and a wrong name must not stop it.
func location(name string, logger *zap.Logger) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		logger.Error("The time zone of teacher.dog is not an IANA name, messages use UTC+5", zap.Error(err))

		return time.FixedZone("UTC+5", int((5 * time.Hour).Seconds()))
	}

	return location
}

// contacts is the answer of the bot about the place. The configuration can replace any line or the whole text.
func contacts(options config.Dogs) string {
	if options.ContactText != "" {
		return options.ContactText
	}

	return strings.Join([]string{
		"📞 Телефон",
		cmp.Or(options.ContactPhone, contactPhone),
		"",
		"📍 Где меня найти",
		cmp.Or(options.ContactAddress, contactAddress),
		cmp.Or(options.ContactLandmark, contactLandmark),
		"",
		"🗺 Яндекс Карты (маршрут и точка)",
		cmp.Or(options.ContactMapsLink, contactMapsLink),
	}, "\n")
}

// portalURL is the personal page of a client. The link works without a password.
func (c *Composer) portalURL(accessToken string) string {
	return c.siteURL + "/booking/client/" + accessToken
}
