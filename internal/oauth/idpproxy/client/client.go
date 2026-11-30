package client

import "time"

type Client struct {
	ID          string
	RedirectURI string
	CreatedAt   time.Time
}
