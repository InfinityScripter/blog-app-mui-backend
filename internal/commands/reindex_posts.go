package commands

import (
	"context"
	"fmt"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	postsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/postsearch"
)

func reindexPosts(ctx context.Context, env Env) error {
	search := postsearch.New(env.Config.Clients.OpenSearch.BaseURL, env.Logger)

	posts, err := postsrepo.New(env.BlogDB).GetPosts(ctx, entities.PostFilter{})
	if err != nil {
		return err
	}

	if err = search.Reindex(ctx, posts); err != nil {
		return err
	}

	_, err = fmt.Fprintf(env.Out, "reindexed %d posts\n", len(posts))

	return err
}
