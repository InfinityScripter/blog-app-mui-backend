package commands

import (
	"context"
	"fmt"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/setup"
)

// check prepares everything that the service needs and does not start it. A deploy runs it before the switch,
// so a mistake in the environment shows up while the current version still works.
func check(ctx context.Context, env Env) error {
	// The service starts without the booking database and only writes to the log about it. A deploy must stop.
	dogsDB, err := openDatabase(ctx, env.Config.DogsDatabase, "dogs_teacher", env.Logger)
	if err != nil {
		return err
	}
	defer dogsDB.Close()

	if _, err = setup.New(ctx, env.Config, env.Logger); err != nil {
		return err
	}

	_, err = fmt.Fprintln(env.Out, "The service is ready to start")

	return err
}
