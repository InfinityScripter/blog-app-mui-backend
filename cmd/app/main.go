// The API of aifirst.us.com and teacher.dog.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	static "github.com/InfinityScripter/blog-app-mui-backend/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/commands"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/config"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/logger"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/setup"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	environment := config.Environment(os.Getenv("APP_ENV"))
	if environment == "" {
		environment = config.EnvironmentLocal
	}

	options, err := config.Load(static.Files, environment, os.LookupEnv)
	if err != nil {
		return err
	}

	log, err := logger.New(options.Logger)
	if err != nil {
		return err
	}

	defer func() { _ = log.Sync() }()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if len(os.Args) > 1 {
		return commands.Run(ctx, options, log, os.Args[1], os.Args[2:], os.Stdout)
	}

	app, err := setup.New(ctx, options, log)
	if err != nil {
		return err
	}

	return app.Run(ctx)
}
