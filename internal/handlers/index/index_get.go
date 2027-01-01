// Package index draws the list of all operations for a person who opens the address of the API.
package index

import (
	"bytes"
	"cmp"
	_ "embed"
	"fmt"
	"html/template"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/middleware"
)

//go:embed index.html
var page string

type section struct {
	Title       string
	Description string
	Operations  []operation
}

type operation struct {
	Method  string
	Path    string
	Access  middleware.AuthMode
	Summary string
}

// Render returns the page with one section per spec.
func Render(specs []*openapi3.T) ([]byte, error) {
	layout, err := template.New("index").Parse(page)
	if err != nil {
		return nil, fmt.Errorf("index page: %w", err)
	}

	sections := make([]section, 0, len(specs))

	for _, spec := range specs {
		operations, err := list(spec)
		if err != nil {
			return nil, fmt.Errorf("index page: %s: %w", spec.Info.Title, err)
		}

		sections = append(sections, section{Title: spec.Info.Title, Description: spec.Info.Description, Operations: operations})
	}

	var result bytes.Buffer

	if err = layout.Execute(&result, sections); err != nil {
		return nil, fmt.Errorf("index page: %w", err)
	}

	return result.Bytes(), nil
}

func list(spec *openapi3.T) ([]operation, error) {
	var operations []operation

	for path, item := range spec.Paths.Map() {
		for method, details := range item.Operations() {
			policy, err := middleware.ReadPolicy(details)
			if err != nil {
				return nil, err
			}

			operations = append(operations, operation{Method: method, Path: path, Access: policy.Auth, Summary: details.Summary})
		}
	}

	slices.SortFunc(operations, func(a, b operation) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Method, b.Method))
	})

	return operations, nil
}
