// Package commands has maintenance tasks that an operator runs by hand or from a deploy script: `app <command>`.
package commands

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/migrations"
)

// Env is what every command receives.
type Env struct {
	Config *config.Config
	Logger *zap.Logger
	BlogDB *postgres.DB
	// Args are the words after the name of the command.
	Args []string
	Out  io.Writer
}

type command struct {
	about string
	run   func(ctx context.Context, env Env) error
}

// all lists the commands. Each one lives in the file with its name.
func all() map[string]command {
	return map[string]command{
		"check":             {about: "prepare the service without starting it, a deploy does it first", run: check},
		"seed-changelog":    {about: "add known model releases to an empty changelog", run: seedChangelog},
		"reindex-posts":     {about: "fill the search index from the database", run: reindexPosts},
		"relevance-summary": {about: "show what the relevance filter of the news bot drops", run: relevanceSummary},
		"import-benchmarks": {about: "load a snapshot of model measurements from a file", run: importBenchmarks},
	}
}

// Run finds the command, prepares the database and runs it.
func Run(ctx context.Context, options *config.Config, logger *zap.Logger, name string, args []string, out io.Writer) error {
	task, ok := all()[name]
	if !ok {
		return fmt.Errorf("unknown command %q\n\n%s", name, Usage())
	}

	db, err := openDatabase(ctx, options.BlogDatabase, "blog_app", logger)
	if err != nil {
		return err
	}
	defer db.Close()

	return task.run(ctx, Env{Config: options, Logger: logger, BlogDB: db, Args: args, Out: out})
}

// openDatabase connects to a database and applies its migrations.
func openDatabase(ctx context.Context, options config.Database, name string, logger *zap.Logger) (*postgres.DB, error) {
	db, err := postgres.New(ctx, options.URL, options.MaxConnections)
	if err != nil {
		return nil, err
	}

	if err = db.Migrate(ctx, migrations.Files, name, logger); err != nil {
		db.Close()

		return nil, err
	}

	return db, nil
}

// Usage lists the commands.
func Usage() string {
	var text strings.Builder

	text.WriteString("Usage: app [command]\n\nWithout a command the service starts.\n\n")

	commands := all()

	for _, name := range slices.Sorted(maps.Keys(commands)) {
		fmt.Fprintf(&text, "  %-20s %s\n", name, commands[name].about)
	}

	return text.String()
}
