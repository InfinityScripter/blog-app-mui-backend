package posts

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	postsmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/posts/mocks"
	usersmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users/mocks"
	coversmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/covers/mocks"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/postsearch"
	searchmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/postsearch/mocks"
	translationmocks "github.com/InfinityScripter/blog-app-mui-backend/internal/services/translation/mocks"
)

type serviceSuite struct {
	suite.Suite

	posts       *postsmocks.MockRepository
	users       *usersmocks.MockRepository
	covers      *coversmocks.MockService
	search      *searchmocks.MockService
	translation *translationmocks.MockService
	service     Service
}

func TestService(t *testing.T) {
	suite.Run(t, new(serviceSuite))
}

func (s *serviceSuite) SetupTest() {
	controller := gomock.NewController(s.T())
	s.posts = postsmocks.NewMockRepository(controller)
	s.users = usersmocks.NewMockRepository(controller)
	s.covers = coversmocks.NewMockService(controller)
	s.search = searchmocks.NewMockService(controller)
	s.translation = translationmocks.NewMockService(controller)
	s.service = New(Dependencies{
		Posts:       s.posts,
		Users:       s.users,
		Covers:      s.covers,
		Search:      s.search,
		Translation: s.translation,
		Logger:      zap.NewNop(),
	})
}

// keepOriginal makes the translation return the same posts.
func (s *serviceSuite) keepOriginal(lang entities.Lang) {
	s.translation.EXPECT().TranslateSummaries(gomock.Any(), gomock.Any(), lang).
		DoAndReturn(func(_ context.Context, posts []entities.Post, _ entities.Lang) []entities.Post { return posts })
}

// expectOwner makes the post "p" belong to the user "u".
func (s *serviceSuite) expectOwner() {
	s.users.EXPECT().GetUserByID(gomock.Any(), "u").Return(entities.User{ID: "u"}, nil)
	s.posts.EXPECT().GetPost(gomock.Any(), "p").Return(entities.Post{ID: "p", UserID: "u"}, nil)
}

func (s *serviceSuite) TestListShowsOnlyWhatTheViewerMaySee() {
	for name, test := range map[string]struct {
		viewer *entities.Actor
		want   entities.PostFilter
	}{
		"visitor": {viewer: nil, want: entities.PostFilter{Publish: entities.PublishPublished}},
		"user":    {viewer: &entities.Actor{ID: "u", Role: entities.RoleUser}, want: entities.PostFilter{UserID: "u"}},
		"admin":   {viewer: &entities.Actor{ID: "a", Role: entities.RoleAdmin}, want: entities.PostFilter{}},
		"news bot": {
			viewer: &entities.Actor{ID: "a", Role: entities.RoleAdmin, IsService: true},
			want:   entities.PostFilter{Publish: entities.PublishPublished},
		},
	} {
		s.Run(name, func() {
			s.keepOriginal(entities.LangEN)
			s.posts.EXPECT().GetPosts(gomock.Any(), test.want).Return([]entities.Post{{ID: "1"}}, nil)

			list, err := s.service.ListPosts(s.T().Context(), ListRequest{Viewer: test.viewer, Lang: entities.LangEN})

			s.Require().NoError(err)
			s.Require().Len(list.Posts, 1)
		})
	}
}

func (s *serviceSuite) TestListClampsPage() {
	for name, test := range map[string]struct {
		page          PageRequest
		limit, offset int
	}{
		"standard size": {page: PageRequest{Number: 3}, limit: 20, offset: 40},
		"too small":     {page: PageRequest{Number: 0, Size: new(0)}, limit: 1, offset: 0},
		"too big":       {page: PageRequest{Number: 2, Size: new(1000)}, limit: 100, offset: 100},
	} {
		s.Run(name, func() {
			s.keepOriginal(entities.LangRU)
			s.posts.EXPECT().GetNewestPosts(gomock.Any(), gomock.Any(), test.limit, test.offset).Return([]entities.Post{{}}, nil)
			s.posts.EXPECT().CountPosts(gomock.Any(), gomock.Any()).Return(test.offset+2, nil)

			list, err := s.service.ListPosts(s.T().Context(), ListRequest{Lang: entities.LangRU, Page: &test.page})

			s.Require().NoError(err)
			s.Require().True(list.HasMore)
		})
	}
}

func (s *serviceSuite) TestLatestDropsTheOpenPost() {
	all := []entities.Post{{Title: "A"}, {Title: "B"}, {Title: "C"}, {Title: "D"}, {Title: "E"}}

	for slug, want := range map[string][]entities.Post{
		"b": {{Title: "A"}, {Title: "C"}, {Title: "D"}, {Title: "E"}},
		"x": {{Title: "A"}, {Title: "B"}, {Title: "C"}, {Title: "D"}},
	} {
		s.Run(slug, func() {
			s.keepOriginal(entities.LangRU)
			s.posts.EXPECT().GetNewestPosts(gomock.Any(), entities.PostFilter{Publish: entities.PublishPublished}, 5, 0).
				Return(append([]entities.Post{}, all...), nil)

			posts, err := s.service.GetLatestPosts(s.T().Context(), slug, entities.LangRU)

			s.Require().NoError(err)
			s.Require().Equal(want, posts)
		})
	}
}

func (s *serviceSuite) TestSearchKeepsTheOrderOfTheIndex() {
	s.keepOriginal(entities.LangRU)
	s.search.EXPECT().FindPosts(gomock.Any(), postsearch.Query{Text: "ai", Limit: 50}).
		Return([]string{"best", "hidden", "good"}, nil)
	// "hidden" became a draft, the index does not know it yet.
	s.posts.EXPECT().GetPosts(gomock.Any(), entities.PostFilter{
		Publish: entities.PublishPublished,
		IDs:     []string{"best", "hidden", "good"},
	}).Return([]entities.Post{{ID: "good"}, {ID: "best"}}, nil)

	posts, err := s.service.SearchPosts(s.T().Context(), SearchRequest{Text: " ai ", Lang: entities.LangRU})

	s.Require().NoError(err)
	s.Require().Equal([]entities.Post{{ID: "best"}, {ID: "good"}}, posts)
}

func (s *serviceSuite) TestSearchFallsBackToTheDatabase() {
	s.keepOriginal(entities.LangRU)
	s.search.EXPECT().FindPosts(gomock.Any(), postsearch.Query{Text: "ai", AuthorID: "u", Limit: 50}).
		Return(nil, errors.New("connection refused"))
	s.posts.EXPECT().GetNewestPosts(gomock.Any(), entities.PostFilter{UserID: "u", Title: "ai"}, 50, 0).
		Return([]entities.Post{{ID: "1"}}, nil)

	posts, err := s.service.SearchPosts(s.T().Context(), SearchRequest{
		Viewer: &entities.Actor{ID: "u"}, Text: "ai", OnlyOwn: true, Lang: entities.LangRU,
	})

	s.Require().NoError(err)
	s.Require().Len(posts, 1)
}

func (s *serviceSuite) TestCreatePublishedPost() {
	// arrange
	author := entities.User{ID: "u", Name: "Ann", AvatarURL: new("/ann.png")}
	cover := entities.Cover{URL: "https://cover", CreditName: new("Bob"), CreditURL: new("https://bob")}

	var saved entities.Post

	s.users.EXPECT().GetUserByID(gomock.Any(), "u").Return(author, nil)
	s.covers.EXPECT().PickCover(gomock.Any(), []string{"ai"}, "Title").Return(cover, nil)
	s.posts.EXPECT().CreatePost(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, post entities.Post) (entities.Post, error) {
			saved = post

			return post, nil
		})
	s.search.EXPECT().IndexPost(gomock.Any(), gomock.Any())
	s.translation.EXPECT().WarmPost(gomock.Any(), gomock.Any())

	// act
	_, err := s.service.CreatePost(s.T().Context(), "u", entities.PostPatch{
		Title: new("Title"), Tags: &[]string{"ai"}, Publish: new(entities.PublishPublished),
	})

	// assert
	s.Require().NoError(err)
	s.Require().NotEmpty(saved.ID)
	s.Require().Equal(entities.PostAuthor{Name: "Ann", AvatarURL: new("/ann.png")}, saved.Author)
	s.Require().Equal(cover, entities.Cover{URL: saved.CoverURL, CreditName: saved.CoverCreditName, CreditURL: saved.CoverCreditURL})
}

// A draft is not for readers yet, so nobody pays for its translation. An own picture stays as it is.
func (s *serviceSuite) TestCreateDraftWithOwnCover() {
	s.users.EXPECT().GetUserByID(gomock.Any(), "u").Return(entities.User{ID: "u"}, nil)
	s.posts.EXPECT().CreatePost(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, post entities.Post) (entities.Post, error) { return post, nil })
	s.search.EXPECT().IndexPost(gomock.Any(), gomock.Any())

	post, err := s.service.CreatePost(s.T().Context(), "u", entities.PostPatch{Title: new("T"), CoverURL: new("/own.png")})

	s.Require().NoError(err)
	s.Require().Equal(entities.PublishDraft, post.Publish)
	s.Require().Equal("/own.png", post.CoverURL)
}

// The post may disappear between the check of the owner and the change.
func (s *serviceSuite) TestUpdateOfDeletedPost() {
	s.expectOwner()
	s.posts.EXPECT().UpdatePost(gomock.Any(), "p", gomock.Any()).Return(entities.Post{}, repositories.ErrNotFound)

	_, err := s.service.UpdatePost(s.T().Context(), "u", "p", entities.PostPatch{})

	failure, ok := errors.AsType[*apperr.Error](err)
	require.True(s.T(), ok)
	s.Require().Equal(http.StatusNotFound, failure.Status)
}

// The index is the only way to find a post by its text, so every change goes there.
func (s *serviceSuite) TestChangesReachTheIndex() {
	changed := entities.Post{ID: "p", UserID: "u", Title: "New"}

	for name, change := range map[string]func(ctx context.Context) (entities.Post, error){
		"edit": func(ctx context.Context) (entities.Post, error) {
			return s.service.UpdatePost(ctx, "u", "p", entities.PostPatch{Title: new("New")})
		},
		"publish": func(ctx context.Context) (entities.Post, error) {
			return s.service.SetPublish(ctx, "u", "p", entities.PublishPublished)
		},
	} {
		s.Run(name, func() {
			s.expectOwner()
			s.posts.EXPECT().UpdatePost(gomock.Any(), "p", gomock.Any()).Return(changed, nil)
			s.search.EXPECT().IndexPost(gomock.Any(), changed)

			post, err := change(s.T().Context())

			s.Require().NoError(err)
			s.Require().Equal(changed, post)
		})
	}
}

func (s *serviceSuite) TestDeletedPostLeavesTheIndex() {
	s.expectOwner()
	gomock.InOrder(
		s.posts.EXPECT().DeletePost(gomock.Any(), "p").Return(nil),
		s.search.EXPECT().RemovePost(gomock.Any(), "p"),
	)

	s.Require().NoError(s.service.DeletePost(s.T().Context(), "u", "p"))
}

func (s *serviceSuite) TestPostIsTranslated() {
	original, translated := entities.Post{ID: "p", Title: "Привет"}, entities.Post{ID: "p", Title: "Hello"}

	s.posts.EXPECT().GetPost(gomock.Any(), "p").Return(original, nil)
	s.translation.EXPECT().TranslatePost(gomock.Any(), original, entities.LangEN).Return(translated)

	details, err := s.service.GetPost(s.T().Context(), "p", entities.LangEN)

	s.Require().NoError(err)
	s.Require().Equal(translated, details.Post)
}
