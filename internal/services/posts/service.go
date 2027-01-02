// Package posts has the rules of articles and news: who sees and changes them, how they are found.
package posts

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	postsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/posts"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/covers"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/postsearch"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/services/translation"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
	maxFound        = 50
	latestCount     = 4
)

// Messages for people. The site shows them as they are.
const (
	messageNoUser    = "Пользователь не найден"
	messageNotFound  = "Пост не найден"
	messageForbidden = "Нет доступа к данному посту"
	messageSignIn    = "Отсутствует токен авторизации"
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service works with posts.
type Service interface {
	// ListPosts returns what the viewer may see: all posts for an admin, own posts for a user, published ones for others.
	ListPosts(ctx context.Context, request ListRequest) (List, error)
	GetPost(ctx context.Context, id string, lang entities.Lang) (Details, error)
	// GetLatestPosts returns the newest published posts without the one that has the slug.
	GetLatestPosts(ctx context.Context, openSlug string, lang entities.Lang) ([]entities.Post, error)
	SearchPosts(ctx context.Context, request SearchRequest) ([]entities.Post, error)
	CreatePost(ctx context.Context, userID string, fields entities.PostPatch) (entities.Post, error)
	// UpdatePost and the next two methods work only for the author of the post.
	UpdatePost(ctx context.Context, userID, id string, patch entities.PostPatch) (entities.Post, error)
	SetPublish(ctx context.Context, userID, id string, status entities.PublishStatus) (entities.Post, error)
	DeletePost(ctx context.Context, userID, id string) error
	// UpdateAnyPost and DeleteAnyPost are for admins.
	UpdateAnyPost(ctx context.Context, id string, patch entities.PostPatch) (entities.Post, error)
	DeleteAnyPost(ctx context.Context, id string) error
	AddView(ctx context.Context, id string) (int, error)
}

// ListRequest selects posts for a list.
type ListRequest struct {
	Viewer     *entities.Actor
	Tag        string
	ExcludeTag string
	Lang       entities.Lang
	// Page is nil for the whole list.
	Page *PageRequest
}

// PageRequest is a part of a list. Wrong numbers are moved into the allowed range.
type PageRequest struct {
	// Number starts from 1.
	Number int
	// Size is nil for the standard size.
	Size *int
}

// List is the result of ListPosts. Total and HasMore are known only for a page.
type List struct {
	Posts   []entities.Post
	Total   int
	HasMore bool
}

// Details is a post with the current accounts of the people who answered to comments, by id.
type Details struct {
	Post         entities.Post
	ReplyAuthors map[string]entities.User
}

// SearchRequest is a text to find.
type SearchRequest struct {
	Viewer *entities.Actor
	Text   string
	// OnlyOwn searches the posts of the viewer, drafts too. Otherwise only published posts are found.
	OnlyOwn bool
	Lang    entities.Lang
}

// Dependencies are the parts that the service uses.
type Dependencies struct {
	Posts       postsrepo.Repository
	Users       usersrepo.Repository
	Covers      covers.Service
	Search      postsearch.Service
	Translation translation.Service
	Logger      *zap.Logger
}

type service struct {
	Dependencies
}

// New creates the service.
func New(dependencies Dependencies) Service {
	return &service{Dependencies: dependencies}
}

func (s *service) ListPosts(ctx context.Context, request ListRequest) (List, error) {
	filter := visibleTo(request.Viewer)
	filter.Tag = request.Tag
	filter.ExcludeTag = request.ExcludeTag

	list, err := s.getList(ctx, filter, request.Page)
	if err != nil {
		return List{}, err
	}

	list.Posts = s.Translation.TranslateSummaries(ctx, list.Posts, request.Lang)

	return list, nil
}

func (s *service) getList(ctx context.Context, filter entities.PostFilter, page *PageRequest) (List, error) {
	if page == nil {
		posts, err := s.Posts.GetPosts(ctx, filter)

		return List{Posts: posts}, err
	}

	size := defaultPageSize
	if page.Size != nil {
		size = min(max(*page.Size, 1), maxPageSize)
	}

	offset := (max(page.Number, 1) - 1) * size

	posts, err := s.Posts.GetNewestPosts(ctx, filter, size, offset)
	if err != nil {
		return List{}, err
	}

	total, err := s.Posts.CountPosts(ctx, filter)

	return List{Posts: posts, Total: total, HasMore: offset+len(posts) < total}, err
}

func (s *service) GetPost(ctx context.Context, id string, lang entities.Lang) (Details, error) {
	post, err := s.Posts.GetPost(ctx, id)
	if err != nil {
		return Details{}, translateNotFound(err, "Post not found")
	}

	authors, err := s.getReplyAuthors(ctx, post.Comments)
	if err != nil {
		return Details{}, err
	}

	return Details{Post: s.Translation.TranslatePost(ctx, post, lang), ReplyAuthors: authors}, nil
}

func (s *service) getReplyAuthors(ctx context.Context, comments []entities.Comment) (map[string]entities.User, error) {
	var ids []string

	for _, comment := range comments {
		for _, reply := range comment.ReplyComment {
			ids = append(ids, reply.UserID)
		}
	}

	if len(ids) == 0 {
		return nil, nil
	}

	users, err := s.Users.GetUsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	authors := make(map[string]entities.User, len(users))
	for _, user := range users {
		authors[user.ID] = user
	}

	return authors, nil
}

func (s *service) GetLatestPosts(ctx context.Context, openSlug string, lang entities.Lang) ([]entities.Post, error) {
	filter := entities.PostFilter{Publish: entities.PublishPublished}

	// One more than needed: the open post may be among them.
	posts, err := s.Posts.GetNewestPosts(ctx, filter, latestCount+1, 0)
	if err != nil {
		return nil, err
	}

	posts = slices.DeleteFunc(posts, func(post entities.Post) bool { return slug(post.Title) == openSlug })
	if len(posts) == 0 {
		return nil, apperr.NotFound("Posts not found!")
	}

	return s.Translation.TranslateSummaries(ctx, posts[:min(len(posts), latestCount)], lang), nil
}

func (s *service) SearchPosts(ctx context.Context, request SearchRequest) ([]entities.Post, error) {
	scope := entities.PostFilter{Publish: entities.PublishPublished}

	if request.OnlyOwn {
		if !isPerson(request.Viewer) {
			return nil, apperr.Unauthorized(messageSignIn)
		}

		scope = entities.PostFilter{UserID: request.Viewer.ID}
	}

	posts, err := s.find(ctx, scope, strings.TrimSpace(request.Text))
	if err != nil {
		return nil, err
	}

	return s.Translation.TranslateSummaries(ctx, posts, request.Lang), nil
}

func (s *service) find(ctx context.Context, scope entities.PostFilter, text string) ([]entities.Post, error) {
	ids, err := s.Search.FindPosts(ctx, postsearch.Query{Text: text, AuthorID: scope.UserID, Limit: maxFound})
	if err != nil {
		if !errors.Is(err, postsearch.ErrDisabled) {
			s.Logger.Warn("OpenSearch failed, PostgreSQL searches instead", zap.Error(err))
		}

		scope.Title = text

		return s.Posts.GetNewestPosts(ctx, scope, maxFound, 0)
	}

	// The index may be late, so the database checks the scope again.
	scope.IDs = ids

	posts, err := s.Posts.GetPosts(ctx, scope)
	if err != nil {
		return nil, err
	}

	slices.SortFunc(posts, func(left, right entities.Post) int {
		return slices.Index(ids, left.ID) - slices.Index(ids, right.ID)
	})

	return posts, nil
}

func (s *service) CreatePost(ctx context.Context, userID string, fields entities.PostPatch) (entities.Post, error) {
	author, err := s.getAuthor(ctx, userID)
	if err != nil {
		return entities.Post{}, err
	}

	post := entities.Post{
		ID:              uuid.NewString(),
		Publish:         entities.PublishDraft,
		Title:           utils.Value(fields.Title),
		Description:     utils.Value(fields.Description),
		Content:         utils.Value(fields.Content),
		CoverURL:        utils.Value(fields.CoverURL),
		Tags:            utils.Value(fields.Tags),
		MetaTitle:       utils.Value(fields.MetaTitle),
		MetaDescription: utils.Value(fields.MetaDescription),
		MetaKeywords:    utils.Value(fields.MetaKeywords),
		FavoritePerson:  utils.Value(fields.FavoritePerson),
		UserID:          userID,
		Author:          author,
	}

	if fields.Publish != nil {
		post.Publish = *fields.Publish
	}

	if post.CoverURL == "" {
		cover, err := s.Covers.PickCover(ctx, post.Tags, post.Title)
		if err != nil {
			return entities.Post{}, err
		}

		post.CoverURL, post.CoverCreditName, post.CoverCreditURL = cover.URL, cover.CreditName, cover.CreditURL
	}

	created, err := s.Posts.CreatePost(ctx, post)
	if err != nil {
		return entities.Post{}, err
	}

	s.Search.IndexPost(ctx, created)

	if created.Publish == entities.PublishPublished {
		s.Translation.WarmPost(ctx, created)
	}

	return created, nil
}

func (s *service) UpdatePost(
	ctx context.Context,
	userID, id string,
	patch entities.PostPatch,
) (entities.Post, error) {
	author, err := s.checkOwner(ctx, userID, id)
	if err != nil {
		return entities.Post{}, err
	}

	patch.Author = &author

	return s.update(ctx, id, patch, messageNotFound)
}

func (s *service) SetPublish(
	ctx context.Context,
	userID, id string,
	status entities.PublishStatus,
) (entities.Post, error) {
	if _, err := s.checkOwner(ctx, userID, id); err != nil {
		return entities.Post{}, err
	}

	return s.update(ctx, id, entities.PostPatch{Publish: &status}, messageNotFound)
}

func (s *service) UpdateAnyPost(ctx context.Context, id string, patch entities.PostPatch) (entities.Post, error) {
	return s.update(ctx, id, patch, "Post not found")
}

func (s *service) update(
	ctx context.Context,
	id string,
	patch entities.PostPatch,
	notFound string,
) (entities.Post, error) {
	post, err := s.Posts.UpdatePost(ctx, id, patch)
	if err != nil {
		return entities.Post{}, translateNotFound(err, notFound)
	}

	s.Search.IndexPost(ctx, post)

	return post, nil
}

func (s *service) DeletePost(ctx context.Context, userID, id string) error {
	if _, err := s.checkOwner(ctx, userID, id); err != nil {
		return err
	}

	return s.DeleteAnyPost(ctx, id)
}

func (s *service) DeleteAnyPost(ctx context.Context, id string) error {
	if err := s.Posts.DeletePost(ctx, id); err != nil {
		return err
	}

	s.Search.RemovePost(ctx, id)

	return nil
}

func (s *service) AddView(ctx context.Context, id string) (int, error) {
	views, err := s.Posts.AddView(ctx, id)

	return views, translateNotFound(err, "Post not found")
}

// checkOwner returns the name and the picture of the user when the post belongs to them.
func (s *service) checkOwner(ctx context.Context, userID, id string) (entities.PostAuthor, error) {
	author, err := s.getAuthor(ctx, userID)
	if err != nil {
		return author, err
	}

	post, err := s.Posts.GetPost(ctx, id)
	if err != nil {
		return author, translateNotFound(err, messageNotFound)
	}

	if post.UserID != userID {
		return author, apperr.Forbidden(messageForbidden)
	}

	return author, nil
}

func (s *service) getAuthor(ctx context.Context, userID string) (entities.PostAuthor, error) {
	user, err := s.Users.GetUserByID(ctx, userID)
	if errors.Is(err, repositories.ErrNotFound) {
		return entities.PostAuthor{}, apperr.Unauthorized(messageNoUser)
	}

	return entities.PostAuthor{Name: user.Name, AvatarURL: user.AvatarURL}, err
}

func visibleTo(viewer *entities.Actor) entities.PostFilter {
	switch {
	case !isPerson(viewer):
		return entities.PostFilter{Publish: entities.PublishPublished}
	case viewer.IsAdmin():
		return entities.PostFilter{}
	default:
		return entities.PostFilter{UserID: viewer.ID}
	}
}

// isPerson is false for the news bot: it reads the public lists, drafts of the owner are not for it.
func isPerson(viewer *entities.Actor) bool {
	return viewer != nil && !viewer.IsService
}

func translateNotFound(err error, message string) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return apperr.NotFound(message)
	}

	return err
}
