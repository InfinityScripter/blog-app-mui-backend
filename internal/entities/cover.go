package entities

// Cover is a picture for a post. Photos from Unsplash must show the name and the link of the photographer.
type Cover struct {
	URL        string
	CreditName *string
	CreditURL  *string
}

// ReservedPhoto is a photo from Unsplash that waits for a post.
type ReservedPhoto struct {
	URL        string `db:"url"`
	Topic      string `db:"topic"`
	CreditName string `db:"credit_name"`
	CreditURL  string `db:"credit_url"`
	// DownloadLocation is the address that Unsplash wants to be called when the photo gets on a page.
	DownloadLocation *string `db:"download_location"`
}
