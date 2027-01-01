package commands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	benchmarksrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/benchmarks"
	benchmarksservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/benchmarks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

// importBenchmarks publishes a snapshot from a file, for example with the history of another storage. The file becomes
// the current snapshot even when the database has a newer one: the next check adds fresh measurements to it.
func importBenchmarks(ctx context.Context, env Env) error {
	if len(env.Args) != 1 {
		return errors.New("usage: app import-benchmarks <file>")
	}

	data, err := os.ReadFile(env.Args[0])
	if err != nil {
		return err
	}

	var snapshot entities.BenchmarkSnapshot
	if err = json.Unmarshal(data, &snapshot); err != nil {
		return fmt.Errorf("read the snapshot: %w", err)
	}

	if err = benchmarksservice.Validate(snapshot); err != nil {
		return err
	}

	if snapshot.PublishedAt == nil {
		snapshot.PublishedAt = new(timestamp.New(time.Now()))
	}

	repository := benchmarksrepo.New(env.BlogDB)

	done, err := repository.DoExclusively(ctx, func(ctx context.Context) error {
		return repository.CreateSnapshot(ctx, snapshot, snapshot.PublishedAt.Time)
	})
	if err != nil {
		return err
	}

	if !done {
		return errors.New("a check of measurements is running, try again in a minute")
	}

	_, err = fmt.Fprintf(env.Out, "Imported %d models, %d changes and %d trend points\n",
		len(snapshot.Samples), len(snapshot.History), len(snapshot.Trends))

	return err
}
