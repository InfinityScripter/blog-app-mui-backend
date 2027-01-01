package entities

// File is an uploaded picture.
type File struct {
	ID string `db:"id"`
	// Name is unique, OriginalName is the name on the computer of the user.
	Name         string `db:"filename"`
	OriginalName string `db:"originalname"`
	ContentType  string `db:"mimetype"`
	OwnerID      string `db:"user_id"`
	Data         []byte `db:"data"`
}
