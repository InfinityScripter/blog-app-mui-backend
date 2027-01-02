package posts

import (
	"context"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	postsservice "github.com/InfinityScripter/blog-app-mui-backend/internal/services/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

// PostDetailsGetHandler shows one post.
type PostDetailsGetHandler struct {
	postsService postsservice.Service
}

// NewPostDetailsGetHandler creates the handler.
func NewPostDetailsGetHandler(postsService postsservice.Service) *PostDetailsGetHandler {
	return &PostDetailsGetHandler{postsService: postsService}
}

// Process handles GET /api/post/details.
func (h *PostDetailsGetHandler) Process(
	ctx context.Context,
	request api.PostDetailsGetRequestObject,
) (api.PostDetailsGetResponseObject, error) {
	if request.Params.Id == "" {
		return nil, apperr.BadRequest("Invalid post id")
	}

	details, err := h.postsService.GetPost(ctx, request.Params.Id, entities.ParseLang(utils.Value(request.Params.Lang)))
	if err != nil {
		return nil, err
	}

	post := newPost(details.Post)
	post.TotalComments = len(details.Post.Comments)

	for _, comment := range post.Comments {
		for index := range comment.ReplyComment {
			reply := &comment.ReplyComment[index]

			if author, ok := details.ReplyAuthors[reply.UserId]; ok {
				reply.UserName = &author.Name
				reply.UserAvatar = author.AvatarURL
			}
		}
	}

	return api.PostDetailsGet200JSONResponse{Post: post}, nil
}
