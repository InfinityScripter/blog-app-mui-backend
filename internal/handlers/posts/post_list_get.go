// Package posts answers requests about articles, news and comments.
package posts

import (
	"context"
	"regexp"
	"strconv"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/requestctx"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// PostListGetHandler lists posts.
type PostListGetHandler struct {
	postsService postsservice.Service
}

// NewPostListGetHandler creates the handler.
func NewPostListGetHandler(postsService postsservice.Service) *PostListGetHandler {
	return &PostListGetHandler{postsService: postsService}
}

// Process handles GET /api/post/list.
func (h *PostListGetHandler) Process(ctx context.Context, request api.PostListGetRequestObject) (api.PostListGetResponseObject, error) {
	page, err := parsePage(request.Params.Page, request.Params.Limit)
	if err != nil {
		return nil, err
	}

	list, err := h.postsService.ListPosts(ctx, postsservice.ListRequest{
		Viewer:     requestctx.Actor(ctx),
		Tag:        utils.Value(request.Params.Tag),
		ExcludeTag: utils.Value(request.Params.ExcludeTag),
		Lang:       entities.ParseLang(utils.Value(request.Params.Lang)),
		Page:       page,
	})
	if err != nil {
		return nil, err
	}

	response := api.PostListGet200JSONResponse{Posts: make([]api.Post, 0, len(list.Posts))}

	for _, post := range list.Posts {
		item := newPostWithoutContent(post)
		item.TotalComments = len(post.Comments)
		item.ReadingTime = new(postsservice.ReadingTime(post.Content))

		response.Posts = append(response.Posts, item)
	}

	if page != nil {
		response.Total = &list.Total
		response.HasMore = &list.HasMore
	}

	return response, nil
}

var digits = regexp.MustCompile(`^\d+$`)

// parsePage returns nil when the client wants the whole list.
func parsePage(page, limit *string) (*postsservice.PageRequest, error) {
	if page == nil && limit == nil {
		return nil, nil
	}

	result := &postsservice.PageRequest{Number: 1}

	if page != nil {
		number, err := parseNumber("page", *page)
		if err != nil {
			return nil, err
		}

		result.Number = number
	}

	if limit != nil {
		size, err := parseNumber("limit", *limit)
		if err != nil {
			return nil, err
		}

		result.Size = &size
	}

	return result, nil
}

// parseNumber accepts only digits. A very big number becomes maxNumber.
func parseNumber(name, text string) (int, error) {
	if !digits.MatchString(text) {
		return 0, apperr.BadRequest(name + ": must be a positive integer")
	}

	// On an overflow Atoi returns the biggest number together with the error.
	number, _ := strconv.Atoi(text)

	return min(number, maxNumber), nil
}
