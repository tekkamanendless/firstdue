package firstdue

import (
	"context"
	"fmt"
)

type GetApparatusesInput struct {
	_ string `api:"httppath:/v1/apparatuses"`
	_ string `api:"httpmethod:GET"`
}

type GetApparatusesOutput struct {
	List  []GetApparatusesResponseApparatus `json:"list"`
	Total int                               `json:"total"`
}

type GetApparatusesResponseApparatus struct {
	UUID     string  `json:"uuid"`
	Name     string  `json:"name"`
	UnitCode *string `json:"unit_code"` // The unit code that maps back to the dispatch information.
	UseCode  string  `json:"use_code"`
	UseName  string  `json:"use_name"`
}

func (c *Client) GetApparatuses(ctx context.Context, input GetApparatusesInput) (output GetApparatusesOutput, err error) {
	err = c.restClient.DoFull(ctx, input, &output, c.restOptions()...)
	if err != nil {
		return output, fmt.Errorf("getapparatuses: %w", err)
	}
	return output, nil
}
