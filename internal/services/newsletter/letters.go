package newsletter

import (
	_ "embed"
	"net/url"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
)

const (
	senderName = "AI First — рассылка"
	// urlMark is the place for a link in a letter.
	urlMark = "{{url}}"
)

var (
	//go:embed letters/confirm.html
	confirmLetter string
	//go:embed letters/unsubscribe.html
	unsubscribeFooter string
)

func (s *service) newConfirmLetter(email, token string) mailer.Letter {
	return mailer.Letter{
		SenderName: senderName,
		To:         email,
		Subject:    "Подтвердите подписку на рассылку",
		HTML:       strings.ReplaceAll(confirmLetter, urlMark, s.newLink("confirm", token)),
	}
}

// newDigestLetter adds a personal link to unsubscribe to the common text.
func (s *service) newDigestLetter(digest Digest, recipient entities.DigestRecipient) mailer.Letter {
	html := digest.HTML

	if recipient.UnsubscribeToken != nil {
		html += strings.ReplaceAll(unsubscribeFooter, urlMark, s.newLink("unsubscribe", *recipient.UnsubscribeToken))
	}

	return mailer.Letter{SenderName: senderName, To: recipient.Email, Subject: digest.Subject, HTML: html}
}

// newLink returns a page of the site. The site needs the slash before the query.
func (s *service) newLink(page, token string) string {
	return s.siteURL + "/newsletter/" + page + "/?token=" + url.QueryEscape(token)
}
