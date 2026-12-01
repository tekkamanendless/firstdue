package firstdue

import (
	"context"
	"fmt"
)

type GetStationsRequest struct {
	_ string `api:"httppath:/v1/stations"`
	_ string `api:"httpmethod:GET"`
}

type GetStationsResponse struct {
	List  []GetStationsResponseStation `json:"list"`
	Total int                          `json:"total"`
}

type GetStationsResponseStation struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

func (c *Client) GetStations(ctx context.Context) (output GetStationsResponse, err error) {
	input := GetStationsRequest{}
	err = c.restClient.DoFull(ctx, input, &output, c.restOptions()...)
	if err != nil {
		return output, fmt.Errorf("getstations: %w", err)
	}
	return output, nil
}
