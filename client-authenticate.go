package firstdue

import (
	"context"
	"fmt"
	"time"
)

type PostAuthTokenInput struct {
	_         string `api:"httppath:/v1/auth/token"`
	_         string `api:"httpmethod:POST"`
	_         string `api:"header:Content-Type:application/json"`
	GrantType string `json:"grant_type"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type PostAuthTokenOutput struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
}

func (c *Client) Authenticate(ctx context.Context, username string, password string) error {
	input := PostAuthTokenInput{
		GrantType: "client_credentials",
		Email:     username,
		Password:  password,
	}
	var output PostAuthTokenOutput
	err := c.restClient.DoFull(ctx, input, &output, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("authenticate: %w", err)
	}
	c.config.Token = output.AccessToken
	c.config.TokenExpiration = time.Now().Add(time.Duration(output.ExpiresIn) * time.Second)
	return nil
}
