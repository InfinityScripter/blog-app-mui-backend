package entities

import (
	"time"
)

// PublishStatus says who sees a post.
type PublishStatus string

// Statuses from the posts table.
const (
	PublishDraft     PublishStatus = "draft"
	PublishPublished PublishStatus = "published"
)

// Post is an article or a news item with every column of the table.
type Post struct {
	ID              string           `db:"id"`
	Publish         PublishStatus    `db:"publish"`
	Title           string           `db:"title"`
	Description     string           `db:"description"`
	Content         string           `db:"content"`
	CoverURL        string           `db:"cover_url"`
	CoverCreditName *string          `db:"cover_credit_name"`
	CoverCreditURL  *string          `db:"cover_credit_url"`
	Tags            []string         `db:"tags"`
	MetaTitle       string           `db:"meta_title"`
	MetaDescription string           `db:"meta_description"`
	MetaKeywords    []string         `db:"meta_keywords"`
	TotalViews      int              `db:"total_views"`
	TotalShares     int              `db:"total_shares"`
	TotalComments   int              `db:"total_comments"`
	TotalFavorites  int              `db:"total_favorites"`
	FavoritePerson  []FavoritePerson `db:"favorite_person"`
	Comments        []Comment        `db:"comments"`
	UserID          string           `db:"user_id"`
	Author          PostAuthor       `db:"author"`
	CreatedAt       time.Time        `db:"created_at"`
	UpdatedAt       time.Time        `db:"updated_at"`
}

// PostAuthor is a copy of the name and the picture at the moment of writing.
type PostAuthor struct {
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatarUrl"`
}

// FavoritePerson is someone who liked a post.
type FavoritePerson struct {
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatarUrl"`
}

// Comment is stored inside the post.
type Comment struct {
	ID           string    `json:"id"`
	UserID       string    `json:"userId"`
	Name         string    `json:"name"`
	AvatarURL    *string   `json:"avatarUrl"`
	Message      string    `json:"message"`
	PostedAt     time.Time `json:"postedAt"`
	ReplyComment []Reply   `json:"replyComment"`
}

// Reply is an answer to a comment.
type Reply struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Name      string    `json:"name"`
	AvatarURL *string   `json:"avatarUrl"`
	Message   string    `json:"message"`
	TagUser   *string   `json:"tagUser,omitempty"`
	PostedAt  time.Time `json:"postedAt"`
}
