package firstdue

import (
	"context"
	"fmt"
)

type GetDispatchesInput struct {
	_     string    `api:"httppath:/v1/dispatches"`
	_     string    `api:"httpmethod:GET"`
	Page  int       `api:"query:page,omitempty"`
	Since Timestamp `api:"query:since,omitempty"`
}

type GetDispatchesOutput []struct {
	ID               int       `json:"id"`
	Type             string    `json:"type"`
	Message          string    `json:"message"`
	Address          string    `json:"address"`
	Address2         string    `json:"address2"`
	City             string    `json:"city"`
	StateCode        string    `json:"state_code"`
	Latitude         float64   `json:"latitude"`
	Longitude        float64   `json:"longitude"`
	UnitCodes        []string  `json:"unit_codes"`
	IncidentTypeCode string    `json:"incident_type_code"`
	StatusCode       string    `json:"status_code"`
	XrefID           string    `json:"xref_id"`
	CreatedAt        Timestamp `json:"created_at"`
}

func (c *Client) GetDispatches(ctx context.Context, input GetDispatchesInput) (output GetDispatchesOutput, err error) {
	err = c.restClient.DoFull(ctx, input, &output, c.restOptions()...)
	if err != nil {
		return output, fmt.Errorf("getdispatches: %w", err)
	}
	return output, nil
}
