package firstdue

import (
	"context"
)

// Raw performs a raw HTTP request to the FirstDue API.
// It handles authentication, request creation, and response parsing.
//
// Input and output are expected to be JSON-serializable structures.  If omitted, they will not be sent or parsed.
func (c *Client) Raw(ctx context.Context, method string, path string, input any, output any) error {
	return c.restClient.Do(ctx, method, path, input, output, c.restOptions()...)
}
