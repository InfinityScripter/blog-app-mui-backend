package posts

import (
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	api "github.com/InfinityScripter/blog-app-mui-backend/internal/generated/openapi/posts"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/timestamp"
)

func newPost(post entities.Post) api.Post {
	result := newPostWithoutContent(post)
	result.Content = &post.Content

	return result
}

func newPostWithoutContent(post entities.Post) api.Post {
	people := make([]api.FavoritePerson, 0, len(post.FavoritePerson))
	for _, person := range post.FavoritePerson {
		people = append(people, api.FavoritePerson{Name: person.Name, AvatarUrl: person.AvatarURL})
	}

	return api.Post{
		LegacyId:        post.ID,
		Id:              post.ID,
		Publish:         api.PublishStatus(post.Publish),
		Title:           post.Title,
		Description:     post.Description,
		CoverUrl:        post.CoverURL,
		CoverCreditName: post.CoverCreditName,
		CoverCreditUrl:  post.CoverCreditURL,
		// An empty list must be [] in JSON, not null.
		Tags:            append([]string{}, post.Tags...),
		MetaTitle:       post.MetaTitle,
		MetaDescription: post.MetaDescription,
		MetaKeywords:    append([]string{}, post.MetaKeywords...),
		TotalViews:      post.TotalViews,
		TotalShares:     post.TotalShares,
		TotalComments:   post.TotalComments,
		TotalFavorites:  post.TotalFavorites,
		FavoritePerson:  people,
		Comments:        newComments(post.Comments),
		UserId:          post.UserID,
		Author:          api.PostAuthor{Name: post.Author.Name, AvatarUrl: post.Author.AvatarURL},
		CreatedAt:       timestamp.New(post.CreatedAt),
		UpdatedAt:       timestamp.New(post.UpdatedAt),
	}
}

func newComments(comments []entities.Comment) []api.Comment {
	result := make([]api.Comment, 0, len(comments))

	for _, comment := range comments {
		replies := make([]api.Reply, 0, len(comment.ReplyComment))

		for _, reply := range comment.ReplyComment {
			replies = append(replies, api.Reply{
				Id:        reply.ID,
				UserId:    reply.UserID,
				Name:      reply.Name,
				AvatarUrl: reply.AvatarURL,
				Message:   reply.Message,
				TagUser:   reply.TagUser,
				PostedAt:  timestamp.New(reply.PostedAt),
			})
		}

		result = append(result, api.Comment{
			Id:           comment.ID,
			UserId:       comment.UserID,
			Name:         comment.Name,
			AvatarUrl:    comment.AvatarURL,
			Message:      comment.Message,
			PostedAt:     timestamp.New(comment.PostedAt),
			ReplyComment: replies,
		})
	}

	return result
}
