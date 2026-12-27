package jobs

import (
	"github.com/google/uuid"
)

const KindProcessListingImage = "process_listing_image"

type ImageSource struct {
	UploadKey string `json:"upload_key"` //which client sent uploads/
	ObjectKey string `json:"object_key"` //listings/sdfds... final keys
}

type ProcessImagePayload struct {
	ListingID uuid.UUID     `json:"listing_id"`
	Sources   []ImageSource `json:"sources"`
}
