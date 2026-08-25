package security

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
)

// GenerateBunnyToken produces the SHA-256 access token Bunny Stream expects
// for signed embed URLs: SHA256(tokenKey + videoID + expiresUnix), hex encoded.
func GenerateBunnyToken(tokenKey, videoID string, expiresUnix int64) string {
	sum := sha256.Sum256([]byte(tokenKey + videoID + strconv.FormatInt(expiresUnix, 10)))
	return hex.EncodeToString(sum[:])
}

// BunnyEmbedURL builds a signed, expiring iframe URL for a Bunny Stream video.
func BunnyEmbedURL(libraryID, tokenKey, videoID string, expiresUnix int64) string {
	return fmt.Sprintf(
		"https://iframe.mediadelivery.net/embed/%s/%s?token=%s&expires=%d",
		libraryID,
		videoID,
		GenerateBunnyToken(tokenKey, videoID, expiresUnix),
		expiresUnix,
	)
}
