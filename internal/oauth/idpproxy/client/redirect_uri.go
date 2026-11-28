package client

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var ErrInvalidRedirectURI = errors.New("invalid redirect URI")

// ValidateRedirectURI validates a client redirect URI.
func ValidateRedirectURI(uri string) error {
	if uri == "" {
		return fmt.Errorf("%w: URI is empty", ErrInvalidRedirectURI)
	}

	// A redirect URI must not contain a fragment, even an empty one.
	if strings.Contains(uri, "#") {
		return fmt.Errorf("%w: fragment is not allowed", ErrInvalidRedirectURI)
	}

	parsed, err := url.Parse(uri)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidRedirectURI, err)
	}

	if parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.Opaque != "" {
		return fmt.Errorf("%w: HTTPS URL with a host is required", ErrInvalidRedirectURI)
	}

	if parsed.User != nil {
		return fmt.Errorf("%w: user information is not allowed", ErrInvalidRedirectURI)
	}

	return nil
}
