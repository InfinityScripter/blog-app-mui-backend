package auth

import (
	_ "embed"
	"fmt"
	"html/template"
	"net/url"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/mailer"
)

var (
	//go:embed letters/verification.html
	verificationHTML string
	//go:embed letters/reset_password.html
	resetPasswordHTML string
	//go:embed letters/reset_password.txt
	resetPasswordText string
)

// letterData fills both templates.
type letterData struct {
	Code string
	Link string
}

func (s *service) verificationLetter(email, code string) (mailer.Letter, error) {
	data := letterData{Code: code, Link: s.link("/auth/verify", email, code)}
	html, err := render(verificationHTML, data)

	return mailer.Letter{SenderName: "Blog App Support", To: email, Subject: "Email Verification", HTML: html}, err
}

func (s *service) resetPasswordLetter(email, code string) (mailer.Letter, error) {
	data := letterData{Code: code, Link: s.link("/auth/update-password", email, code)}
	html, err := render(resetPasswordHTML, data)

	return mailer.Letter{
		To:      email,
		Subject: "Password Reset Code",
		HTML:    html,
		Text:    fmt.Sprintf(resetPasswordText, data.Code, data.Link),
	}, err
}

// link opens a page of the site with the form already filled in.
func (s *service) link(path, email, code string) string {
	return s.frontendURL + path + "?email=" + url.QueryEscape(email) + "&code=" + code
}

func render(text string, data letterData) (string, error) {
	page, err := template.New("letter").Parse(text)
	if err != nil {
		return "", fmt.Errorf("parse letter: %w", err)
	}

	var html strings.Builder
	if err = page.Execute(&html, data); err != nil {
		return "", fmt.Errorf("fill letter: %w", err)
	}

	return html.String(), nil
}
