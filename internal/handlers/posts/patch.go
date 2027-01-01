package posts

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
)

// newPatch reads the fields that people edit. The spec has already checked their types.
func newPatch(body api.EditPostRequest) (entities.PostPatch, error) {
	patch := entities.PostPatch{
		Publish:         (*entities.PublishStatus)(body.Publish),
		Description:     body.Description,
		Content:         body.Content,
		MetaTitle:       body.MetaTitle,
		MetaDescription: body.MetaDescription,
	}

	if title := trim(body.Title); title != "" {
		patch.Title = &title
	}

	if body.FavoritePerson != nil {
		people := make([]entities.FavoritePerson, 0, len(*body.FavoritePerson))
		for _, person := range *body.FavoritePerson {
			people = append(people, entities.FavoritePerson{Name: person.Name, AvatarURL: person.AvatarUrl})
		}

		patch.FavoritePerson = &people
	}

	var err error

	if patch.Tags, err = parseList(body.Tags); err != nil {
		return patch, err
	}

	if patch.MetaKeywords, err = parseList(body.MetaKeywords); err != nil {
		return patch, err
	}

	patch.CoverURL, err = parseCover(body.CoverUrl)

	return patch, err
}

// parseList accepts a list, a text with commas and null, which clears the field. It returns nil for an absent field.
func parseList(raw api.StringList) (*[]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}

	list := []string{}

	switch raw[0] {
	case 'n':
		return &list, nil
	case '"':
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return nil, err
		}

		for item := range strings.SplitSeq(text, ",") {
			list = append(list, trim(item))
		}

		return &list, nil
	default:
		err := json.Unmarshal(raw, &list)

		return &list, err
	}
}

// parseCover accepts an address and an object from the upload form. It returns nil when there is no address in it.
func parseCover(raw api.CoverInput) (*string, error) {
	var cover string

	if bytes.HasPrefix(raw, []byte("{")) {
		var uploaded api.UploadedCover
		if err := json.Unmarshal(raw, &uploaded); err != nil {
			return nil, err
		}

		if uploaded.Path != nil {
			cover = *uploaded.Path
		}
	} else if len(raw) > 0 {
		if err := json.Unmarshal(raw, &cover); err != nil {
			return nil, err
		}
	}

	if trim(cover) == "" {
		return nil, nil
	}

	return &cover, nil
}

// fieldNames lists the fields that the client sent, for the audit trail.
func fieldNames(body api.EditPostRequest) []string {
	names := []string{}

	for _, field := range []struct {
		name string
		sent bool
	}{
		{"title", body.Title != ""},
		{"publish", body.Publish != nil},
		{"metaKeywords", body.MetaKeywords != nil},
		{"content", body.Content != nil},
		{"tags", body.Tags != nil},
		{"metaTitle", body.MetaTitle != nil},
		{"coverUrl", body.CoverUrl != nil},
		{"metaDescription", body.MetaDescription != nil},
		{"description", body.Description != nil},
		{"favoritePerson", body.FavoritePerson != nil},
	} {
		if field.sent {
			names = append(names, field.name)
		}
	}

	return names
}
