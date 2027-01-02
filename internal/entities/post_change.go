package entities

// PostFilter selects posts. Empty fields do not filter.
type PostFilter struct {
	UserID     string
	Publish    PublishStatus
	Tag        string
	ExcludeTag string
	// Title is a part of the title in any letter case.
	Title string
	// IDs works when it is not nil.
	IDs []string
}

// PostPatch is the part of a post that people edit. Nil fields stay as they are.
type PostPatch struct {
	Publish         *PublishStatus
	Title           *string
	Description     *string
	Content         *string
	CoverURL        *string
	Tags            *[]string
	MetaTitle       *string
	MetaDescription *string
	MetaKeywords    *[]string
	FavoritePerson  *[]FavoritePerson
	Author          *PostAuthor
}
