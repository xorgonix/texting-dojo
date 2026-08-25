package security

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

func TestGenerateBunnyTokenMatchesSHA256Formula(t *testing.T) {
	tokenKey, videoID := "secret-key", "abc-123"
	expires := int64(1900000000)

	want := sha256.Sum256([]byte(tokenKey + videoID + fmt.Sprint(expires)))
	if got := GenerateBunnyToken(tokenKey, videoID, expires); got != hex.EncodeToString(want[:]) {
		t.Errorf("GenerateBunnyToken() = %q, want %q", got, hex.EncodeToString(want[:]))
	}

	if GenerateBunnyToken(tokenKey, videoID, expires) == GenerateBunnyToken(tokenKey, videoID, expires+1) {
		t.Error("token should change when expiry changes")
	}
	if GenerateBunnyToken(tokenKey, videoID, expires) == GenerateBunnyToken("other-key", videoID, expires) {
		t.Error("token should change when key changes")
	}
}

func TestBunnyEmbedURLFormat(t *testing.T) {
	url := BunnyEmbedURL("lib-42", "key", "vid-9", 1234)
	for _, want := range []string{
		"https://iframe.mediadelivery.net/embed/lib-42/vid-9?token=",
		"&expires=1234",
	} {
		if !strings.Contains(url, want) {
			t.Errorf("embed URL %q missing %q", url, want)
		}
	}
}
