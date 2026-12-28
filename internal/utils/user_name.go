package utils

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

var nonAlphaNumeric = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(value string) string {
	return slugify(value)
}

func slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))

	value = nonAlphaNumeric.ReplaceAllString(value, "-")

	value = strings.Trim(value, "-")

	return value
}

func GenerateUserName(email string) string {
	parts := strings.Split(email, "@")
	prefix := parts[0]
	username := strings.ToLower(prefix)
	if plusIdx := strings.Index(username, "+"); plusIdx != -1 {
		username = username[:plusIdx]
	}
	reg := regexp.MustCompile(`[^a-z0-9_]`)
	username = reg.ReplaceAllString(username, "")
	if len(username) < 3 {
		username = "user_" + username
	}
	if len(username) > 20 {
		username = username[:20]
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	suffix := r.Intn(9000) + 1000

	return username + strconv.Itoa(suffix)
}

func GenerateUniqueSlug(title string) string {
	slug := slugify(title)

	if slug == "" {
		slug = "artwork"
	}

	return fmt.Sprintf(
		"%s-%s",
		slug,
		uuid.NewString()[:8],
	)
}
