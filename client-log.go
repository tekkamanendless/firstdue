package firstdue

import (
	"context"
	"fmt"
)

type GetLogsSettingsInput struct {
	_ string `api:"httppath:/v1/logs/settings"`
	_ string `api:"httpmethod:GET"`
}

type GetLogsSettingsOutput struct {
	IsFdapiConnectorLogEnabled bool `json:"is_fdapi_connector_log_enabled"`
}

func (c *Client) GetLogsSettings(ctx context.Context, input GetLogsSettingsInput) (output GetLogsSettingsOutput, err error) {
	err = c.restClient.DoFull(ctx, input, &output, c.restOptions()...)
	if err != nil {
		return output, fmt.Errorf("getlogssettings: %w", err)
	}
	return output, nil
}

type PostLogsInput struct {
	_         string `api:"httppath:/v1/logs"`
	_         string `api:"httpmethod:POST"`
	_         string `api:"header:Content-Type:application/json"`
	Message   string `json:"message"`
	LevelCode string `json:"level_code"`
	Category  string `json:"category"`
}

func (c *Client) PostLogs(ctx context.Context, input PostLogsInput) error {
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("postlogs: %w", err)
	}
	return nil
}

type PostLogsBatchInput struct {
	_    string                  `api:"httppath:/v1/logs/batch"`
	_    string                  `api:"httpmethod:POST"`
	_    string                  `api:"header:Content-Type:application/json"`
	Logs []PostLogsPatchInputLog `api:"body"`
}
type PostLogsPatchInputLog struct {
	Message   string `json:"message"`
	LevelCode string `json:"level_code"`
	Category  string `json:"category"`
}

func (c *Client) PostLogsBatch(ctx context.Context, input PostLogsBatchInput) error {
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("postlogsbatch: %w", err)
	}
	return nil
}
