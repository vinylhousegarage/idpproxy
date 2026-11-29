package client

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateRedirectURI(t *testing.T) {
	tests := []struct {
		name    string
		uri     string
		wantErr bool
	}{
		{
			name: "accepts HTTPS URL",
			uri:  "https://client.example.com/callback",
		},
		{
			name: "accepts HTTPS URL with port and query",
			uri:  "https://client.example.com:8443/callback?source=idpproxy",
		},
		{
			name:    "rejects empty URI",
			uri:     "",
			wantErr: true,
		},
		{
			name:    "rejects relative URI",
			uri:     "/callback",
			wantErr: true,
		},
		{
			name:    "rejects URI without host",
			uri:     "https:///callback",
			wantErr: true,
		},
		{
			name:    "rejects HTTP URL",
			uri:     "http://client.example.com/callback",
			wantErr: true,
		},
		{
			name:    "rejects localhost HTTP URL",
			uri:     "http://localhost:3000/callback",
			wantErr: true,
		},
		{
			name:    "rejects URL with fragment",
			uri:     "https://client.example.com/callback#section",
			wantErr: true,
		},
		{
			name:    "rejects URL with user information",
			uri:     "https://user:password@client.example.com/callback",
			wantErr: true,
		},
		{
			name:    "rejects malformed URL",
			uri:     "https://client.example.com/%zz",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRedirectURI(tt.uri)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}
