package h1

import (
	"net/http"
	"strings"
	"time"
)

// NewHackeroneInput is the input parameters for NewHackerone.
//
// Username must be provided.
// Token is optional, if not provided it will be read from ~/.config/h1_token.
type NewHackeroneInput struct {
	Username string `json:"username"`

	Token string `json:"token"`

	// HTTPClient is used for API requests. If nil, http.DefaultClient is used
	// unless Timeout is set.
	HTTPClient *http.Client `json:"-"`

	// Timeout configures the default HTTP client timeout when HTTPClient is nil.
	// A zero value preserves the default no-timeout behavior.
	Timeout time.Duration `json:"-"`
}

func NewHackerone(input *NewHackeroneInput) *Hackerone {
	if input.Token == "" {
		input.Token = GetH1Token()
	}

	var client Client
	if input.HTTPClient != nil {
		client = input.HTTPClient
	} else {
		client = http.DefaultClient
		if input.Timeout > 0 {
			client = &http.Client{Timeout: input.Timeout}
		}
	}

	return &Hackerone{
		username: input.Username,
		token:    strings.Trim(input.Token, " \t\n"),
		client:   client,
	}
}

type Client interface {
	Do(req *http.Request) (*http.Response, error)
}

type Hackerone struct {
	token    string
	username string
	client   Client
}
