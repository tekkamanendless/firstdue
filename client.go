package firstdue

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/tekkamanendless/httperror"
	"github.com/tekkamanendless/restapiclient"
)

// BaseURL is the default base URL for the FirstDue API.
const BaseURL = "https://sizeup.firstduesizeup.com/fd-api"

type ClientConfig struct {
	BaseURL         string       // The base URL for API requests; if empty, the default will be used.
	Token           string       // The API "Bearer" token for authentication.
	TokenExpiration time.Time    // The expiration time of the token (if zero, then the token never expires).
	HTTPClient      *http.Client // The HTTP client to use.
}

// Client is a client for the FirstDue API.
type Client struct {
	config     ClientConfig
	restClient restapiclient.Client
}

// ClientOption is a function that configures a Client.
type ClientOption func(*ClientConfig)

// NewClient returns a new client for the FirstDue API.
func NewClient(opts ...ClientOption) *Client {
	config := ClientConfig{
		BaseURL:    BaseURL,
		HTTPClient: &http.Client{},
	}
	for _, opt := range opts {
		opt(&config)
	}

	c := &Client{
		config: config,
		restClient: restapiclient.New(
			restapiclient.OptionBaseURL(config.BaseURL),
			restapiclient.OptionHTTPClient(config.HTTPClient),
			restapiclient.OptionErrorHandler(func(response *http.Response) error {
				var errorResponse ErrorResponse
				if err := json.NewDecoder(response.Body).Decode(&errorResponse); err != nil {
					return nil // Use the original error.
				}

				var errs []error
				for _, err := range errorResponse.Errors {
					errs = append(errs, fmt.Errorf("%s: %s: %s", err.Field, err.Code, err.Message))
				}
				if len(errs) == 0 {
					return fmt.Errorf("%w: %s", httperror.ErrorFromStatus(response.StatusCode), errorResponse.Message)
				} else {
					return fmt.Errorf("%w: %s: %w", httperror.ErrorFromStatus(response.StatusCode), errorResponse.Message, errors.Join(errs...))
				}
			}),
		),
	}
	return c
}

// WithHTTPClient sets the HTTP client to use for requests.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	if httpClient == nil {
		httpClient = &http.Client{}
	}
	return func(c *ClientConfig) {
		c.HTTPClient = httpClient
	}
}

// WithBaseURL sets the base URL for API requests.
func WithBaseURL(baseURL string) ClientOption {
	if baseURL == "" {
		baseURL = BaseURL
	}
	return func(c *ClientConfig) {
		c.BaseURL = baseURL
	}
}

// WithToken sets the API "Bearer" token for authentication.
func WithToken(token string) ClientOption {
	return func(c *ClientConfig) {
		c.Token = token
	}
}

func (c *Client) Token() string {
	return c.config.Token
}

func (c *Client) TokenExpiration() time.Time {
	return c.config.TokenExpiration
}

func (c *Client) TokenExpired() bool {
	if c.config.TokenExpiration.IsZero() {
		return false
	}
	return time.Now().After(c.config.TokenExpiration)
}

func (c *Client) restOptions() []restapiclient.Option {
	var options []restapiclient.Option
	if c.config.Token != "" {
		options = append(options, restapiclient.OptionHeader("Authorization", "Bearer "+c.config.Token))
	}
	return options
}
