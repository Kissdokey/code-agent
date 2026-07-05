package openai

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

type statusError struct {
	code int
	msg  string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("openai status %d: %s", e.code, e.msg)
}

func isRetryable(err error) bool {
	var se *statusError
	if err == nil {
		return false
	}
	if errorsAsStatus(err, &se) {
		return retryableStatus(se.code)
	}
	return true
}

func errorsAsStatus(err error, target **statusError) bool {
	for err != nil {
		if se, ok := err.(*statusError); ok {
			*target = se
			return true
		}
		// unwrap if using fmt.Errorf %w in future
		type unwrapper interface{ Unwrap() error }
		if u, ok := err.(unwrapper); ok {
			err = u.Unwrap()
			continue
		}
		break
	}
	return false
}

// Config holds OpenAI-compatible API settings.
type Config struct {
	BaseURL    string
	APIKey     string
	Model      string
	Timeout    time.Duration
	MaxRetries int
}

// Client calls an OpenAI-compatible chat completions API.
type Client struct {
	cfg  Config
	http *http.Client
}

// NewClient creates a Client with the given config.
func NewClient(cfg Config) *Client {
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 120 * time.Second
	}
	base := strings.TrimRight(cfg.BaseURL, "/")
	return &Client{
		cfg: Config{
			BaseURL:    base,
			APIKey:     cfg.APIKey,
			Model:      cfg.Model,
			Timeout:    cfg.Timeout,
			MaxRetries: cfg.MaxRetries,
		},
		http: &http.Client{Timeout: cfg.Timeout + 10*time.Second},
	}
}

// Name implements provider.Provider.
func (c *Client) Name() string {
	return "codingplan-openai"
}

func (c *Client) endpoint() string {
	return c.cfg.BaseURL + "/chat/completions"
}

func redactKey(msg, key string) string {
	if key == "" {
		return msg
	}
	return strings.ReplaceAll(msg, key, "***")
}

func retryableStatus(code int) bool {
	return code == 429 || code == 502 || code == 503 || code == 504
}
