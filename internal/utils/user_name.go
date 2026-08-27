package utils

import (
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"
)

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
