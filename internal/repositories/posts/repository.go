// Package posts stores articles and news with their comments.
package posts

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
)

var (
	//go:embed queries/add_view.sql
	addViewQuery string
	//go:embed queries/count_posts.sql
	countPostsQuery string
	//go:embed queries/create_post.sql
	createPostQuery string
	//go:embed queries/delete_post.sql
	deletePostQuery string
	//go:embed queries/get_newest_posts.sql
	getNewestPostsQuery string
	//go:embed queries/get_post.sql
	getPostQuery string
	//go:embed queries/get_posts.sql
	getPostsQuery string
	//go:embed queries/lock_comments.sql
	lockCommentsQuery string
	//go:embed queries/save_comments.sql
	saveCommentsQuery string
	//go:embed queries/update_post.sql
	updatePostQuery string
)

//go:generate go tool mockgen -source=repository.go -destination=mocks/repository.go -package=mocks

// Repository stores posts. A missing post is repositories.ErrNotFound.
type Repository interface {
	GetPost(ctx context.Context, id string) (entities.Post, error)
	// GetPosts returns all posts of the filter, the oldest first.
	GetPosts(ctx context.Context, filter entities.PostFilter) ([]entities.Post, error)
	// GetNewestPosts returns a part of the posts, the newest first.
	GetNewestPosts(ctx context.Context, filter entities.PostFilter, limit, offset int) ([]entities.Post, error)
	CountPosts(ctx context.Context, filter entities.PostFilter) (int, error)
	// CreatePost saves a post without comments and views.
	CreatePost(ctx context.Context, post entities.Post) (entities.Post, error)
	// UpdatePost writes only the fields of the patch, so it never loses views and comments that arrive at the same time.
	UpdatePost(ctx context.Context, id string, patch entities.PostPatch) (entities.Post, error)
	// UpdateComments passes the comments to change and saves the result. The row stays locked in between.
	UpdateComments(ctx context.Context, id string, change CommentsChange) (entities.Post, error)
	// AddView returns the new number of views.
	AddView(ctx context.Context, id string) (int, error)
	// DeletePost does nothing when the post does not exist.
	DeletePost(ctx context.Context, id string) error
}

// CommentsChange returns the new comments. An error cancels the change.
type CommentsChange func(comments []entities.Comment) ([]entities.Comment, error)

type repository struct {
	db *postgres.DB
}

// New creates the repository.
func New(db *postgres.DB) Repository {
	return &repository{db: db}
}

func (r *repository) GetPost(ctx context.Context, id string) (entities.Post, error) {
	post, err := postgres.Get[entities.Post](ctx, r.db, getPostQuery, pgx.NamedArgs{"id": id})
	if err != nil {
		return post, fmt.Errorf("posts repository: get post: %w", err)
	}

	return post, nil
}

func (r *repository) GetPosts(ctx context.Context, filter entities.PostFilter) ([]entities.Post, error) {
	posts, err := postgres.Select[entities.Post](ctx, r.db, getPostsQuery, filterArgs(filter))
	if err != nil {
		return nil, fmt.Errorf("posts repository: get posts: %w", err)
	}

	return posts, nil
}

func (r *repository) GetNewestPosts(
	ctx context.Context,
	filter entities.PostFilter,
	limit, offset int,
) ([]entities.Post, error) {
	args := filterArgs(filter)
	args["limit"] = limit
	args["offset"] = offset

	posts, err := postgres.Select[entities.Post](ctx, r.db, getNewestPostsQuery, args)
	if err != nil {
		return nil, fmt.Errorf("posts repository: get newest posts: %w", err)
	}

	return posts, nil
}

func (r *repository) CountPosts(ctx context.Context, filter entities.PostFilter) (int, error) {
	count, err := postgres.Value[int](ctx, r.db, countPostsQuery, filterArgs(filter))
	if err != nil {
		return 0, fmt.Errorf("posts repository: count posts: %w", err)
	}

	return count, nil
}

func (r *repository) CreatePost(ctx context.Context, post entities.Post) (entities.Post, error) {
	created, err := postgres.Get[entities.Post](ctx, r.db, createPostQuery, pgx.NamedArgs{
		"id":                post.ID,
		"publish":           post.Publish,
		"title":             post.Title,
		"description":       post.Description,
		"content":           post.Content,
		"cover_url":         post.CoverURL,
		"cover_credit_name": post.CoverCreditName,
		"cover_credit_url":  post.CoverCreditURL,
		"tags":              notNil(post.Tags),
		"meta_title":        post.MetaTitle,
		"meta_description":  post.MetaDescription,
		"meta_keywords":     notNil(post.MetaKeywords),
		"favorite_person":   notNil(post.FavoritePerson),
		"user_id":           post.UserID,
		"author":            post.Author,
	})
	if err != nil {
		return created, fmt.Errorf("posts repository: create post: %w", err)
	}

	return created, nil
}

func (r *repository) UpdatePost(ctx context.Context, id string, patch entities.PostPatch) (entities.Post, error) {
	post, err := postgres.Get[entities.Post](ctx, r.db, updatePostQuery, pgx.NamedArgs{
		"id":               id,
		"publish":          patch.Publish,
		"title":            patch.Title,
		"description":      patch.Description,
		"content":          patch.Content,
		"cover_url":        patch.CoverURL,
		"tags":             patch.Tags,
		"meta_title":       patch.MetaTitle,
		"meta_description": patch.MetaDescription,
		"meta_keywords":    patch.MetaKeywords,
		"favorite_person":  patch.FavoritePerson,
		"author":           patch.Author,
	})
	if err != nil {
		return post, fmt.Errorf("posts repository: update post: %w", err)
	}

	return post, nil
}

func (r *repository) UpdateComments(ctx context.Context, id string, change CommentsChange) (entities.Post, error) {
	var post entities.Post

	err := r.db.DoInTransaction(ctx, func(ctx context.Context) error {
		comments, err := postgres.Value[[]entities.Comment](ctx, r.db, lockCommentsQuery, pgx.NamedArgs{"id": id})
		if err != nil {
			return fmt.Errorf("posts repository: lock comments: %w", err)
		}

		if comments, err = change(comments); err != nil {
			return err
		}

		post, err = postgres.Get[entities.Post](ctx, r.db, saveCommentsQuery, pgx.NamedArgs{
			"id":             id,
			"comments":       notNil(comments),
			"total_comments": countWithReplies(comments),
		})
		if err != nil {
			return fmt.Errorf("posts repository: save comments: %w", err)
		}

		return nil
	})

	return post, err
}

func (r *repository) AddView(ctx context.Context, id string) (int, error) {
	views, err := postgres.Value[int](ctx, r.db, addViewQuery, pgx.NamedArgs{"id": id})
	if err != nil {
		return 0, fmt.Errorf("posts repository: add view: %w", err)
	}

	return views, nil
}

func (r *repository) DeletePost(ctx context.Context, id string) error {
	if _, err := postgres.Exec(ctx, r.db, deletePostQuery, pgx.NamedArgs{"id": id}); err != nil {
		return fmt.Errorf("posts repository: delete post: %w", err)
	}

	return nil
}

func filterArgs(filter entities.PostFilter) pgx.NamedArgs {
	return pgx.NamedArgs{
		"user_id":     filter.UserID,
		"publish":     filter.Publish,
		"tag":         filter.Tag,
		"exclude_tag": filter.ExcludeTag,
		"title":       filter.Title,
		"ids":         filter.IDs,
	}
}

// notNil keeps SQL NULL out of the columns with JSON lists.
func notNil[T any](list []T) []T {
	if list == nil {
		return []T{}
	}

	return list
}

func countWithReplies(comments []entities.Comment) int {
	total := len(comments)
	for _, comment := range comments {
		total += len(comment.ReplyComment)
	}

	return total
}
