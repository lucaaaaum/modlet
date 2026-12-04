// Package notification holds how modlet tells clients about what happened to
// their reports, following Standard Webhooks (https://www.standardwebhooks.com)
// so clients can verify deliveries with its ready-made libraries.
package notification

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const SecretPrefix = "whsec_"

// NewSecret draws 32 random bytes, within the 24 to 64 Standard Webhooks asks
// for.
func NewSecret() string {
	key := make([]byte, 32)
	rand.Read(key)
	return SecretPrefix + base64.StdEncoding.EncodeToString(key)
}

// Sign returns the webhook-signature header of a delivery: an HMAC-SHA256 of
// its id, timestamp and body under the secret's key. The timestamp is the
// delivery attempt's, so a captured delivery can't be replayed later.
func Sign(secret, deliveryId string, timestamp time.Time, body []byte) (string, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, SecretPrefix))
	if err != nil || !strings.HasPrefix(secret, SecretPrefix) {
		return "", errors.New("malformed webhook secret")
	}
	mac := hmac.New(sha256.New, key)
	fmt.Fprintf(mac, "%s.%s.", deliveryId, strconv.FormatInt(timestamp.Unix(), 10))
	mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)), nil
}

// ValidateURL accepts HTTPS URLs, and plain HTTP only on the local machine,
// for testing: deliveries carry reported content, which shouldn't cross a
// network unencrypted.
func ValidateURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("%q is not an absolute URL", raw)
	}
	switch {
	case parsed.Scheme == "https":
		return nil
	case parsed.Scheme == "http" && isLocal(parsed.Hostname()):
		return nil
	default:
		return fmt.Errorf("webhook URLs must use https, or http on localhost, and %q doesn't", raw)
	}
}

func isLocal(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
