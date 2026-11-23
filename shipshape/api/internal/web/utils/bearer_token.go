package utils

import (
	"net/http"
	"strings"
)

// BearerToken extracts one Authorization credential. Ambiguous or malformed
// headers return an empty token; cookies, query parameters, and bodies are ignored.
// Extracting a token does not authenticate it.
func BearerToken(r *http.Request) string {
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return ""
	}
	fields := strings.Fields(values[0])
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return ""
	}
	token := fields[1]
	// RFC 6750 b64token alphabet, with optional trailing padding.
	unpadded := strings.TrimRight(token, "=")
	if unpadded == "" {
		return ""
	}
	for _, c := range unpadded {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~+/", c) {
			continue
		}
		return ""
	}
	return token
}
