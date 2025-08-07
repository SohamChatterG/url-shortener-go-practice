package models

// URLMapping defines the structure for our data.
// `json` tags are used for encoding/decoding JSON requests/responses.
// `bson` tags are used by the MongoDB driver to map this struct to a BSON document.
type URLMapping struct {
	ShortCode   string `json:"shortCode" bson:"shortCode"`
	OriginalURL string `json:"originalUrl" bson:"originalUrl"`
}
