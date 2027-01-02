package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"strings"

	"gopkg.in/yaml.v3"
)

// Lookup returns an environment variable and reports whether it is set.
type Lookup func(name string) (string, bool)

// Load reads config.yaml, then config_vars.<environment>.yaml on top of it.
func Load(files fs.FS, environment Environment, lookup Lookup) (*Config, error) {
	config := new(Config)

	for _, name := range []string{"config.yaml", "config_vars." + string(environment) + ".yaml"} {
		if err := decode(files, name, lookup, config); err != nil {
			return nil, fmt.Errorf("config: %s: %w", name, err)
		}
	}

	return config, config.validate()
}

func decode(files fs.FS, name string, lookup Lookup, config *Config) error {
	raw, err := fs.ReadFile(files, name)
	if err != nil {
		return err
	}

	var document yaml.Node
	if err = yaml.Unmarshal(raw, &document); err != nil {
		return err
	}

	expand(&document, lookup)

	expanded, err := yaml.Marshal(&document)
	if err != nil {
		return err
	}

	decoder := yaml.NewDecoder(bytes.NewReader(expanded))
	decoder.KnownFields(true)

	return decoder.Decode(config)
}

// expand replaces ${NAME} and ${NAME:-default} in every scalar.
func expand(node *yaml.Node, lookup Lookup) {
	for _, child := range node.Content {
		expand(child, lookup)
	}

	if node.Kind != yaml.ScalarNode || !strings.Contains(node.Value, "${") {
		return
	}

	node.Value = resolve(node.Value, lookup)
	// The type of the value is known only now.
	node.Tag = ""
	node.Style = 0
}

// resolve replaces placeholders in one text. A default may contain another placeholder.
// An empty variable counts as a missing one. The value of a variable stays as it is.
func resolve(text string, lookup Lookup) string {
	before, rest, found := strings.Cut(text, "${")
	if !found {
		return text
	}

	depth := 1
	end := strings.IndexFunc(rest, func(letter rune) bool {
		switch letter {
		case '{':
			depth++
		case '}':
			depth--
		}

		return depth == 0
	})

	if end < 0 {
		return text
	}

	name, fallback, _ := strings.Cut(rest[:end], ":-")

	value, ok := lookup(name)
	if !ok || value == "" {
		value = resolve(fallback, lookup)
	}

	return before + value + resolve(rest[end+1:], lookup)
}

func (c *Config) validate() error {
	if c.Auth.JWTSecret == "" {
		if c.Environment == EnvironmentProduction {
			return errors.New("JWT_SECRET is not set, the service does not start in production without it")
		}

		c.Auth.JWTSecret = "dev_only_insecure_secret"
	}

	c.HTTPServer.TrustedProxyHops = max(1, c.HTTPServer.TrustedProxyHops)

	// `app check` cannot listen on the port, the running version has it. So a wrong address must show up here.
	if _, err := net.ResolveTCPAddr("tcp", c.HTTPServer.ListenAddress); err != nil {
		return fmt.Errorf("HTTP_LISTEN_ADDRESS: %w", err)
	}

	return nil
}
