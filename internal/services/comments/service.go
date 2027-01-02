// Package comments changes the comments of a post and the answers to them.
package comments

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/apperr"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/repositories"
	postsrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/posts"
	usersrepo "github.com/InfinityScripter/blog-app-mui-backend/internal/repositories/users"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

//go:generate go tool mockgen -source=service.go -destination=mocks/service.go -package=mocks

// Service changes comments. Every method returns the post with all comments.
type Service interface {
	AddComment(ctx context.Context, userID, postID string, comment NewComment) (entities.Post, error)
	// EditComment and DeleteComment work only for the writer of the comment.
	EditComment(ctx context.Context, userID, postID string, target Target, message string) (entities.Post, error)
	DeleteComment(ctx context.Context, userID, postID string, target Target) (entities.Post, error)
}

// NewComment is a text from a reader.
type NewComment struct {
	Message string
	// ParentID is the comment to answer. An empty one means a comment to the post.
	ParentID string
	// TagUser is the name of the person who gets the answer.
	TagUser string
}

// Target points to a comment, or to an answer when ParentID is set.
type Target struct {
	ID       string
	ParentID string
}

type service struct {
	posts postsrepo.Repository
	users usersrepo.Repository
}

// New creates the service.
func New(posts postsrepo.Repository, users usersrepo.Repository) Service {
	return &service{posts: posts, users: users}
}

func (s *service) AddComment(ctx context.Context, userID, postID string, comment NewComment) (entities.Post, error) {
	user, err := s.getUser(ctx, userID)
	if err != nil {
		return entities.Post{}, err
	}

	// Without a picture the site expects an empty text here, not null.
	avatar := utils.Value(user.AvatarURL)
	id, now := uuid.NewString(), time.Now().UTC().Truncate(time.Millisecond)

	return s.change(ctx, postID, func(comments []entities.Comment) ([]entities.Comment, error) {
		if comment.ParentID == "" {
			return append(comments, entities.Comment{
				ID: id, UserID: userID, Name: user.Name, AvatarURL: &avatar, Message: comment.Message, PostedAt: now,
				ReplyComment: []entities.Reply{},
			}), nil
		}

		index := findComment(comments, comment.ParentID)
		if index < 0 {
			return nil, apperr.NotFound("Comment not found")
		}

		reply := entities.Reply{
			ID: id, UserID: userID, Name: user.Name, AvatarURL: &avatar, Message: comment.Message, PostedAt: now,
		}
		if comment.TagUser != "" {
			reply.TagUser = &comment.TagUser
		}

		comments[index].ReplyComment = append(comments[index].ReplyComment, reply)

		return comments, nil
	})
}

func (s *service) EditComment(
	ctx context.Context,
	userID, postID string,
	target Target,
	message string,
) (entities.Post, error) {
	if _, err := s.getUser(ctx, userID); err != nil {
		return entities.Post{}, err
	}

	return s.change(ctx, postID, func(comments []entities.Comment) ([]entities.Comment, error) {
		place, err := findOwn(comments, target, userID, "edit")
		if err != nil {
			return nil, err
		}

		comment := &comments[place.comment]
		if place.isReply {
			comment.ReplyComment[place.reply].Message = message
		} else {
			comment.Message = message
		}

		return comments, nil
	})
}

func (s *service) DeleteComment(ctx context.Context, userID, postID string, target Target) (entities.Post, error) {
	if _, err := s.getUser(ctx, userID); err != nil {
		return entities.Post{}, err
	}

	return s.change(ctx, postID, func(comments []entities.Comment) ([]entities.Comment, error) {
		place, err := findOwn(comments, target, userID, "delete")
		if err != nil {
			return nil, err
		}

		if !place.isReply {
			return slices.Delete(comments, place.comment, place.comment+1), nil
		}

		comment := &comments[place.comment]
		comment.ReplyComment = slices.Delete(comment.ReplyComment, place.reply, place.reply+1)

		return comments, nil
	})
}

func (s *service) change(ctx context.Context, postID string, change postsrepo.CommentsChange) (entities.Post, error) {
	post, err := s.posts.UpdateComments(ctx, postID, change)
	if errors.Is(err, repositories.ErrNotFound) {
		return entities.Post{}, apperr.NotFound("Post not found")
	}

	return post, err
}

func (s *service) getUser(ctx context.Context, id string) (entities.User, error) {
	user, err := s.users.GetUserByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return user, apperr.Unauthorized("Пользователь не найден")
	}

	return user, err
}

// place has the positions of a comment and of an answer inside it.
type place struct {
	comment int
	reply   int
	isReply bool
}

// findOwn refuses comments of other people. action is the verb for the text of the refusal.
func findOwn(comments []entities.Comment, target Target, userID, action string) (place, error) {
	if target.ParentID == "" {
		index := findComment(comments, target.ID)
		if index < 0 {
			return place{}, apperr.NotFound("Comment not found")
		}

		if comments[index].UserID != userID {
			return place{}, apperr.Forbidden("Not authorized to " + action + " this comment")
		}

		return place{comment: index}, nil
	}

	parent := findComment(comments, target.ParentID)
	if parent < 0 {
		return place{}, apperr.NotFound("Parent comment not found")
	}

	replies := comments[parent].ReplyComment

	index := slices.IndexFunc(replies, func(reply entities.Reply) bool { return reply.ID == target.ID })
	if index < 0 {
		return place{}, apperr.NotFound("Reply not found")
	}

	if replies[index].UserID != userID {
		return place{}, apperr.Forbidden("Not authorized to " + action + " this reply")
	}

	return place{comment: parent, reply: index, isReply: true}, nil
}

func findComment(comments []entities.Comment, id string) int {
	return slices.IndexFunc(comments, func(comment entities.Comment) bool { return comment.ID == id })
}
