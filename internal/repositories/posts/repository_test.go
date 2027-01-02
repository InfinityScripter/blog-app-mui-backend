package posts_test

import (
	"errors"
	"strconv"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/postgres/postgrestest"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/posts"
)

func newRepository(t *testing.T) (posts.Repository, *postgres.DB) {
	t.Helper()

	db := postgrestest.New(t, postgrestest.Blog)

	_, err := postgres.Exec(t.Context(), db, `
		INSERT INTO users (id, name, email) VALUES ('ann', 'Ann', 'ann@example.com'), ('bob', 'Bob', 'bob@example.com')`, nil)
	require.NoError(t, err)

	return posts.New(db), db
}

func TestFilters(t *testing.T) {
	// arrange
	repository, db := newRepository(t)

	for number, post := range []entities.Post{
		{ID: "1", Title: "Новости AI", Tags: []string{"ai"}, UserID: "ann", Publish: entities.PublishPublished},
		{ID: "2", Title: "100% news", Tags: []string{"ai", "news"}, UserID: "ann", Publish: entities.PublishDraft},
		{ID: "3", Title: "Other", UserID: "bob", Publish: entities.PublishPublished},
	} {
		_, err := repository.CreatePost(t.Context(), post)
		require.NoError(t, err)

		_, err = postgres.Exec(t.Context(), db, "UPDATE posts SET created_at = TO_TIMESTAMP(@time) WHERE id = @id",
			pgx.NamedArgs{"time": number, "id": post.ID})
		require.NoError(t, err)
	}

	for name, test := range map[string]struct {
		filter entities.PostFilter
		want   []string
	}{
		"all":             {want: []string{"1", "2", "3"}},
		"author":          {filter: entities.PostFilter{UserID: "ann"}, want: []string{"1", "2"}},
		"status":          {filter: entities.PostFilter{Publish: entities.PublishPublished}, want: []string{"1", "3"}},
		"tag":             {filter: entities.PostFilter{Tag: "news"}, want: []string{"2"}},
		"part of a tag":   {filter: entities.PostFilter{Tag: "new"}, want: []string{}},
		"without a tag":   {filter: entities.PostFilter{ExcludeTag: "news"}, want: []string{"1", "3"}},
		"title":           {filter: entities.PostFilter{Title: "NEWS"}, want: []string{"2"}},
		"percent is text": {filter: entities.PostFilter{Title: "1%"}, want: []string{}},
		"ids":             {filter: entities.PostFilter{IDs: []string{"3", "1", "9"}, UserID: "bob"}, want: []string{"3"}},
		"no ids":          {filter: entities.PostFilter{IDs: []string{}}, want: []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			// act
			found, err := repository.GetPosts(t.Context(), test.filter)
			require.NoError(t, err)

			newest, err := repository.GetNewestPosts(t.Context(), test.filter, 1, 0)
			require.NoError(t, err)

			count, err := repository.CountPosts(t.Context(), test.filter)
			require.NoError(t, err)

			// assert
			ids := make([]string, 0, len(found))
			for _, post := range found {
				ids = append(ids, post.ID)
			}

			require.Equal(t, test.want, ids)
			require.Equal(t, len(test.want), count)

			if count > 0 {
				require.Equal(t, test.want[count-1], newest[0].ID)
			}
		})
	}
}

func TestUpdatePostChangesOnlyGivenFields(t *testing.T) {
	// arrange
	repository, _ := newRepository(t)

	before, err := repository.CreatePost(t.Context(), entities.Post{
		ID: "1", Title: "Old", Content: "text", UserID: "ann", Publish: entities.PublishDraft, Tags: []string{"ai"},
		CoverURL: "/old.png", CoverCreditName: new("Ann"), CoverCreditURL: new("https://ann"),
	})
	require.NoError(t, err)

	// act
	same, err := repository.UpdatePost(t.Context(), "1", entities.PostPatch{Title: new("New"), CoverURL: new("/old.png")})
	require.NoError(t, err)

	changed, err := repository.UpdatePost(t.Context(), "1", entities.PostPatch{Tags: &[]string{}, CoverURL: new("/new.png")})
	require.NoError(t, err)

	_, err = repository.UpdatePost(t.Context(), "absent", entities.PostPatch{})
	require.ErrorIs(t, err, repositories.ErrNotFound)

	// assert
	want := before
	want.Title, want.UpdatedAt = "New", same.UpdatedAt
	require.Equal(t, want, same)
	require.False(t, same.UpdatedAt.Before(before.UpdatedAt))

	want.Tags, want.CoverURL, want.CoverCreditName, want.CoverCreditURL = []string{}, "/new.png", nil, nil
	want.UpdatedAt = changed.UpdatedAt
	require.Equal(t, want, changed)
}

func TestParallelCommentsAndViews(t *testing.T) {
	// arrange
	const writers = 10

	repository, _ := newRepository(t)
	_, err := repository.CreatePost(t.Context(), entities.Post{ID: "1", UserID: "ann", Publish: entities.PublishDraft})
	require.NoError(t, err)

	// act
	var group sync.WaitGroup

	for number := range writers {
		group.Go(func() {
			_, err := repository.UpdateComments(t.Context(), "1", func(comments []entities.Comment) ([]entities.Comment, error) {
				return append(comments, entities.Comment{ID: strconv.Itoa(number), ReplyComment: []entities.Reply{{}}}), nil
			})
			if err != nil {
				t.Error(err)
			}
		})
		group.Go(func() {
			if _, err := repository.AddView(t.Context(), "1"); err != nil {
				t.Error(err)
			}
		})
	}

	group.Wait()

	// assert
	post, err := repository.GetPost(t.Context(), "1")
	require.NoError(t, err)
	require.Len(t, post.Comments, writers)
	require.Equal(t, 2*writers, post.TotalComments)
	require.Equal(t, writers, post.TotalViews)
}

func TestRefusedCommentChangesNothing(t *testing.T) {
	repository, _ := newRepository(t)
	before, err := repository.CreatePost(t.Context(), entities.Post{ID: "1", UserID: "ann", Publish: entities.PublishDraft})
	require.NoError(t, err)

	refusal := errors.New("not yours")
	_, err = repository.UpdateComments(t.Context(), "1", func([]entities.Comment) ([]entities.Comment, error) {
		return nil, refusal
	})
	require.ErrorIs(t, err, refusal)

	after, err := repository.GetPost(t.Context(), "1")
	require.NoError(t, err)
	require.Equal(t, before, after)
}
