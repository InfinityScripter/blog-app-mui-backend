// Package middleware protects the operations of the API. What each operation needs is written in its spec.
package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const extensionName = "x-middlewares"

// AuthMode says who may call an operation.
type AuthMode string

// Values of x-middlewares.auth.
const (
	// AuthNone is a public operation.
	AuthNone AuthMode = "none"
	// AuthOptional is a public operation that shows more to a signed-in user.
	AuthOptional AuthMode = "optional"
	// AuthUser needs a signed-in user.
	AuthUser AuthMode = "user"
	// AuthAdmin needs a signed-in admin or the news bot.
	AuthAdmin AuthMode = "admin"
	// AuthDogsAdmin needs a session of the booking site. It has nothing to do with blog users.
	AuthDogsAdmin AuthMode = "dogs-admin"
)

// Policy is the x-middlewares block of one operation.
type Policy struct {
	Auth AuthMode `json:"auth"`
	// RejectServiceToken closes the operation for the news bot.
	RejectServiceToken bool `json:"reject-service-token"`
	// CSRF is for public operations that work with the cookies of a session. Other modes check it on their own.
	CSRF bool `json:"csrf"`
	// Feature hides the operation behind a 404 while the flag is off.
	Feature entities.Flag `json:"feature"`
	// RateLimit counts requests of one IP address.
	RateLimit *RateLimit `json:"rate-limit"`
	// MaxBodyBytes replaces the common limit.
	MaxBodyBytes int64 `json:"max-body-bytes"`
	// WriteTimeout replaces the common time limit for the answer.
	WriteTimeout string `json:"write-timeout"`

	writeTimeout time.Duration
}

// RateLimit allows a number of requests in a time window.
type RateLimit struct {
	// Name is the counter. Operations with one name share it.
	Name     string `json:"name"`
	Requests int    `json:"requests"`
	Window   string `json:"window"`

	window time.Duration
}

type operation struct {
	policy Policy
	route  *routers.Route
}

// readOperations collects policies of a spec. The key is "GET /api/post/{id}".
func readOperations(spec *openapi3.T) (map[string]operation, error) {
	operations := make(map[string]operation)

	for path, item := range spec.Paths.Map() {
		for method, details := range item.Operations() {
			policy, err := ReadPolicy(details)
			if err != nil {
				return nil, fmt.Errorf("spec: %s %s: %w", method, path, err)
			}

			operations[method+" "+path] = operation{
				policy: policy,
				route:  &routers.Route{Spec: spec, Path: path, PathItem: item, Method: method, Operation: details},
			}
		}
	}

	return operations, nil
}

// ReadPolicy returns the x-middlewares block of an operation.
func ReadPolicy(details *openapi3.Operation) (Policy, error) {
	var policy Policy

	raw, err := json.Marshal(details.Extensions[extensionName])
	if err != nil {
		return policy, err
	}

	if err = json.Unmarshal(raw, &policy); err != nil {
		return policy, fmt.Errorf("parse %s: %w", extensionName, err)
	}

	switch policy.Auth {
	case AuthNone, AuthOptional, AuthUser, AuthAdmin, AuthDogsAdmin:
	default:
		return policy, fmt.Errorf("%s.auth is %q, want none, optional, user, admin or dogs-admin", extensionName, policy.Auth)
	}

	if policy.RateLimit != nil {
		if policy.RateLimit.Name == "" || policy.RateLimit.Requests < 1 {
			return policy, errors.New("a rate limit needs a name and a positive number of requests")
		}

		if policy.RateLimit.window, err = config.ParseDuration(policy.RateLimit.Window); err != nil {
			return policy, err
		}
	}

	if policy.WriteTimeout != "" {
		policy.writeTimeout, err = config.ParseDuration(policy.WriteTimeout)
	}

	return policy, err
}

func operationKey(r *http.Request, pattern string) string {
	return r.Method + " " + pattern
}
