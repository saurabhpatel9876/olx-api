// package handlers

// import (
// 	"errors"
// 	"fmt"
// 	"strings"
// 	"time"

// 	"github.com/google/uuid"
// )

// // type ImageSource struct {
// // 	UploadKey string `json:"upload_key"` //which client sent uploads/
// // 	ObjectKey string `json:"object_key"` //listings/sdfds... final keys
// // }

// const (
// 	maxImageBytes      = 5 * 1024 * 1024 //5mb
// 	maxImagePerListing = 10
// 	uploadPrefix       = "uploads"
// 	listingPrefix      = "listings"
// 	presignTTL         = 5 * time.Minute
// )

// var allowdContentTypes = map[string]string{
// 	"image/jpeg": "jpg",
// 	"image/png":  "png",
// 	"image/webp": "webp",
// }

// // uploads/{user_id}{uuid}.jpg
// // objkey= uploads/c24a8cfd-336e-47f4-a9f0-61d38e075f72/7beb4ee0-4a72-43d8-a963-021d48da7e88.jpg
// func mintUploadKey(userID uuid.UUID, ext string) string {
// 	return fmt.Sprintf("%s/%s/%s.%s", uploadPrefix, userID, uuid.New(), ext)
// }

// // {listingsPrefix}{listingId}/{imageID}.jpg
// func mintFinalObjectKey(listingId, imageID uuid.UUID, ext string) string {
// 	return fmt.Sprintf("%s/%s/%s.%s", listingPrefix, listingId, imageID, ext)
// }

// // here we wanted only this part 7beb4ee0-4a72-43d8-a963-021d48da7e88 not whole we wanted to cut from uploads/c24a8cfd-336e-47f4-a9f0-61d38e075f72/7beb4ee0-4a72-43d8-a963-021d48da7e88.jpg
// func parseUploadKeys(key string, userID uuid.UUID) (uuid.UUID, string, error) {
// 	rest, ok := strings.CutPrefix(key, fmt.Sprintf("%s/%s", uploadPrefix, userID))

// 	// prefix := fmt.Sprintf("%s/%s/", uploadPrefix, userID)
// 	// rest, ok := strings.CutPrefix(key, prefix)

// 	if !ok {
// 		return uuid.Nil, "", errors.New("object_keys doesn't belong to this user")
// 	}
// 	if strings.Contains(rest, "/") {
// 		return uuid.Nil, "", errors.New("object_key has unexpected shape")
// 	}
// 	base, ext, ok := strings.Cut(rest, ".")
// 	if !ok || allowedExt(ext) {
// 		return uuid.Nil, "", errors.New("object_key has invalid key extentsion")
// 	}

// 	// if !ok || !allowedExt(ext) {
// 	// 	return uuid.Nil, "", errors.New("object_key has invalid key extension")
// 	// }

// 	id, err := uuid.Parse(base)
// 	if err != nil {
// 		return uuid.Nil, "", errors.New("object key is not a well formed upload key")
// 	}
// 	return id, ext, nil
// }

// func allowedExt(ext string) bool {
// 	for _, e := range allowdContentTypes {
// 		if e == ext {
// 			return true
// 		}
// 	}
// 	return false
// }

package handlers

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	maxImageBytes      = 5 * 1024 * 1024 // 5 MB
	maxImagePerListing = 10
	uploadPrefix       = "uploads"
	listingPrefix      = "listings"
	presignTTL         = 5 * time.Minute
	//todo:currently we convert all inages to jpeg. may be later we'll support other format
	//then we will need to change this..
	imageExt = "jpg"
)

var allowdContentTypes = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/webp": "webp",
}

func mintImagekey(imageId uuid.UUID) string {
	//todo:currently we convert all inages to jpeg. may be later we'll support other format
	//then we will need to change this..
	return fmt.Sprintf("%s.%s", imageId, imageExt)
}

// Generates: uploads/{userID}/{imageID}.jpg
func mintUploadKey(userID uuid.UUID, ext string) string {
	return fmt.Sprintf("%s/%s/%s.%s", uploadPrefix, userID, uuid.New(), ext)
}

// Generates: listings/{listingID}/{imageID}.jpg
func mintFinalObjectKey(listingID, imageID uuid.UUID) string {
	return fmt.Sprintf("%s/%s/%s.%s", listingPrefix, listingID, mintImagekey(imageID))
}

// Parses: uploads/{userID}/{imageID}.jpg
func parseUploadKeys(key string, userID uuid.UUID) (uuid.UUID, string, error) {

	// Remove uploads/{userID} from the beginning.
	// The remaining value will start with "/".
	rest, ok := strings.CutPrefix(
		key,
		fmt.Sprintf("%s/%s", uploadPrefix, userID),
	)

	if !ok {
		return uuid.Nil, "", errors.New("object_key doesn't belong to this user")
	}

	// Remove the leading slash separately.
	rest = strings.TrimPrefix(rest, "/")

	// Reject unexpected additional directories.
	// if strings.Contains(rest, "/") {
	// 	return uuid.Nil, "", errors.New("object_key has unexpected shape")
	// }

	if strings.Contains(rest, "/") {
		return uuid.Nil, "", fmt.Errorf(
			"object_key has unexpected shape: rest=%q",
			rest,
		)
	}

	// Separate image UUID and extension.
	base, ext, ok := strings.Cut(rest, ".")
	if !ok || !allowedExt(ext) {
		return uuid.Nil, "", errors.New("object_key has invalid key extension")
	}

	// Validate image UUID.
	id, err := uuid.Parse(base)
	if err != nil {
		return uuid.Nil, "", errors.New("object_key is not a well formed upload key")
	}

	return id, ext, nil
}

// Checks whether the extension is supported.
func allowedExt(ext string) bool {
	for _, allowedExtension := range allowdContentTypes {
		if allowedExtension == ext {
			return true
		}
	}

	return false
}
