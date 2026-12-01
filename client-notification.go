package firstdue

import (
	"context"
	"encoding/json"
	"fmt"
)

type StringFloat64 float64

func (f StringFloat64) MarshalJSON() ([]byte, error) {
	return json.Marshal(fmt.Sprintf("%f", f))
}

func (f *StringFloat64) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		return nil
	}
	var v float64
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return err
	}
	*f = StringFloat64(v)
	return nil
}

type StringUint64 uint64

func (n StringUint64) MarshalJSON() ([]byte, error) {
	return json.Marshal(fmt.Sprintf("%d", n))
}

func (n *StringUint64) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		return nil
	}
	var v int
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return err
	}
	*n = StringUint64(v)
	return nil
}

type NfirsNotification struct {
	ID                       uint64          `json:"id,omitempty"`
	DispatchNumber           string          `json:"dispatch_number"`
	IncidentNumber           string          `json:"incident_number"`
	DispatchType             string          `json:"dispatch_type"`
	DispatchIncidentTypeCode string          `json:"dispatch_incident_type_code"`
	AlarmAt                  Timestamp       `json:"alarm_at"`
	DispatchNotifiedAt       Timestamp       `json:"dispatch_notified_at"`
	Alarms                   int             `json:"alarms"`
	CADPriority              *string         `json:"cad_priority"`
	PlaceName                *string         `json:"place_name"`
	BusinessName             *string         `json:"business_name"`
	LocationInfo             *string         `json:"location_info"`
	Venue                    *string         `json:"venue"`
	Address                  string          `json:"address"`
	Unit                     *string         `json:"unit"`
	CrossStreets             string          `json:"cross_streets"`
	City                     string          `json:"city"`
	StateCode                string          `json:"state_code"`
	ZipCode                  *string         `json:"zip_code"`
	Latitude                 *StringFloat64  `json:"latitude"`
	Longitude                *StringFloat64  `json:"longitude"`
	Narratives               *string         `json:"narratives"`
	ShiftName                *string         `json:"shift_name"`
	NotificationType         *string         `json:"notification_type"`
	AidTypeCode              *int            `json:"aid_type_code"`
	AidFDIDNumber            json.RawMessage `json:"aid_fdid_number"`  // There seems to be a bug in the API.  The in format is not the out format.
	AidFDIDNumbers           json.RawMessage `json:"aid_fdid_numbers"` // There seems to be a bug in the API.  The in format is not the out format.
	ControlledAt             *Timestamp      `json:"controlled_at"`
	OfficerInCharge          *string         `json:"officer_in_charge"`
	CallCompletedAt          Timestamp       `json:"call_completed_at"`
	Zone                     *string         `json:"zone"`
	HouseNum                 *string         `json:"house_num"`
	PrefixDirection          *string         `json:"prefix_direction"`
	StreetName               *string         `json:"street_name"`
	StreetType               *string         `json:"street_type"`
	SuffixDirection          *string         `json:"suffix_direction"`
	EMSIncidentNumber        *string         `json:"ems_incident_number"`
	EMSResponseNumber        *string         `json:"ems_response_number"`
	Station                  *string         `json:"station"`
	EMDCardNumber            *string         `json:"emd_card_number"`
	PSAPAnsweredAt           *Timestamp      `json:"psap_answered_at"`
}

type PostNfirsNotificationsInput struct {
	_ string `api:"httppath:/v1/nfirs-notifications"`
	_ string `api:"httpmethod:POST"`
	_ string `api:"header:Content-Type:application/json"`
	NfirsNotification
}

type PostNfirsNotificationsOutput struct {
	ID StringUint64 `json:"id"`
}

func (c *Client) PostNfirsNotifications(ctx context.Context, notification NfirsNotification) (output PostNfirsNotificationsOutput, err error) {
	input := PostNfirsNotificationsInput{
		NfirsNotification: notification,
	}
	err = c.restClient.DoFull(ctx, input, &output, c.restOptions()...)
	if err != nil {
		return output, fmt.Errorf("postnfirsnotifications: %w", err)
	}
	return output, nil
}

type DeleteNfirsNotificationsIDInput struct {
	_  string `api:"httppath:/v1/nfirs-notifications/{id}"`
	_  string `api:"httpmethod:DELETE"`
	ID uint64 `api:"path:id"`
}

func (c *Client) DeleteNfirsNotificationsID(ctx context.Context, id uint64) error {
	input := DeleteNfirsNotificationsIDInput{
		ID: id,
	}
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("deletenfirsnotifications: %w", err)
	}
	return nil
}

type GetNfirsNotificationsIDInput struct {
	_  string `api:"httppath:/v1/nfirs-notifications/{id}"`
	_  string `api:"httpmethod:GET"`
	ID uint64 `api:"path:id"`
}

type GetNfirsNotificationsIDOutput NfirsNotification

func (c *Client) GetNfirsNotificationsID(ctx context.Context, id uint64) (output GetNfirsNotificationsIDOutput, err error) {
	input := GetNfirsNotificationsIDInput{
		ID: id,
	}
	err = c.restClient.DoFull(ctx, input, &output, c.restOptions()...)
	if err != nil {
		return output, fmt.Errorf("getnfirsnotificationsid: %w", err)
	}
	return output, nil
}

type PutNfirsNotificationsIDInput struct {
	_  string `api:"httppath:/v1/nfirs-notifications/{id}"`
	_  string `api:"httpmethod:PUT"`
	_  string `api:"header:Content-Type:application/json"`
	ID uint64 `api:"path:id"`
	NfirsNotification
}

func (c *Client) PutNfirsNotificationsID(ctx context.Context, id uint64, notification NfirsNotification) error {
	input := PutNfirsNotificationsIDInput{
		ID:                id,
		NfirsNotification: notification,
	}
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("putnfirsnotificationsid: %w", err)
	}
	return nil
}

type DeleteNfirsNotificationsNumberIDInput struct {
	_  string `api:"httppath:/v1/nfirs-notifications/number/{id}"`
	_  string `api:"httpmethod:DELETE"`
	ID string `api:"path:id"`
}

func (c *Client) DeleteNfirsNotificationsNumberID(ctx context.Context, id string) error {
	input := DeleteNfirsNotificationsNumberIDInput{
		ID: id,
	}
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("deletenfirsnotificationsnumberid: %w", err)
	}
	return nil
}

type PutNfirsNotificationsNumberIDInput struct {
	_  string `api:"httppath:/v1/nfirs-notifications/number/{id}"`
	_  string `api:"httpmethod:PUT"`
	_  string `api:"header:Content-Type:application/json"`
	ID string `api:"path:id"`
	NfirsNotification
}

func (c *Client) PutNfirsNotificationsNumberID(ctx context.Context, id string, notification NfirsNotification) error {
	input := PutNfirsNotificationsNumberIDInput{
		ID:                id,
		NfirsNotification: notification,
	}
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("putnfirsnotificationsnumberid: %w", err)
	}
	return nil
}

type NfirsNotificationApparatus struct {
	UnitCode               string    `json:"unit_code"`
	IsAid                  bool      `json:"is_aid"`
	DispatchAt             Timestamp `json:"dispatch_at"`
	ArriveAt               Timestamp `json:"arrive_at"`
	DispatchAcknowledgedAt Timestamp `json:"dispatch_acknowledged_at"`
	EnrouteAt              Timestamp `json:"enroute_at"`
	ClearAt                Timestamp `json:"clear_at"`
	BackInServiceAt        Timestamp `json:"back_in_service_at"`
	CanceledAt             Timestamp `json:"canceled_at"`
	CanceledStageCode      string    `json:"canceled_stage_code"`
}

type PostNfirsNotificationsIDApparatusesInput struct {
	_  string `api:"httppath:/v1/nfirs-notifications/{id}/apparatuses"`
	_  string `api:"httpmethod:POST"`
	_  string `api:"header:Content-Type:application/json"`
	ID uint64 `api:"path:id"`
	NfirsNotificationApparatus
}

type PostNfirsNotificationsIDApparatusesOutput struct {
	ID StringUint64 `json:"id"`
}

func (c *Client) PostNfirsNotificationsIDApparatuses(ctx context.Context, id uint64, apparatus NfirsNotificationApparatus) (output PostNfirsNotificationsIDApparatusesOutput, err error) {
	input := PostNfirsNotificationsIDApparatusesInput{
		ID:                         id,
		NfirsNotificationApparatus: apparatus,
	}
	err = c.restClient.DoFull(ctx, input, &output, c.restOptions()...)
	if err != nil {
		return output, fmt.Errorf("postnfirsnotificationsidapparatuses: %w", err)
	}
	return output, nil
}

type PutNfirsNotificationsIDApparatusesIDInput struct {
	_           string `api:"httppath:/v1/nfirs-notifications/{id}/apparatuses/{apparatus_id}"`
	_           string `api:"httpmethod:PUT"`
	_           string `api:"header:Content-Type:application/json"`
	ID          uint64 `api:"path:id"`
	ApparatusID uint64 `api:"path:apparatus_id"`
	NfirsNotificationApparatus
}

func (c *Client) PutNfirsNotificationsIDApparatusesID(ctx context.Context, id uint64, apparatusID uint64, apparatus NfirsNotificationApparatus) error {
	input := PutNfirsNotificationsIDApparatusesIDInput{
		ID:                         id,
		ApparatusID:                apparatusID,
		NfirsNotificationApparatus: apparatus,
	}
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("putnfirsnotificationsidapparatusesid: %w", err)
	}
	return nil
}

type DeleteNfirsNotificationsIDApparatusesIDInput struct {
	_           string `api:"httppath:/v1/nfirs-notifications/{id}/apparatuses/{apparatus_id}"`
	_           string `api:"httpmethod:DELETE"`
	ID          uint64 `api:"path:id"`
	ApparatusID uint64 `api:"path:apparatus_id"`
}

func (c *Client) DeleteNfirsNotificationsIDApparatusesID(ctx context.Context, id uint64, apparatusID uint64) error {
	input := DeleteNfirsNotificationsIDApparatusesIDInput{
		ID:          id,
		ApparatusID: apparatusID,
	}
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("deletenfirsnotificationsidapparatusesid: %w", err)
	}
	return nil
}

type GetNfirsNotificationsDispatchNumberIDInput struct {
	_              string `api:"httppath:/v1/nfirs-notifications/dispatch-number/{dispatch_number}"`
	_              string `api:"httpmethod:GET"`
	DispatchNumber string `api:"path:dispatch_number"`
}

type GetNfirsNotificationsDispatchNumberIDOutput NfirsNotification

func (c *Client) GetNfirsNotificationsDispatchNumberID(ctx context.Context, dispatchNumber string) (output GetNfirsNotificationsDispatchNumberIDOutput, err error) {
	input := GetNfirsNotificationsDispatchNumberIDInput{
		DispatchNumber: dispatchNumber,
	}
	err = c.restClient.DoFull(ctx, input, &output, c.restOptions()...)
	if err != nil {
		return output, fmt.Errorf("getnfirsnotificationsdispatchnumberid: %w", err)
	}
	return output, nil
}

type PostNfirsNotificationsNumberIDApparatusesInput struct {
	_  string `api:"httppath:/v1/nfirs-notifications/number/{id}/apparatuses"`
	_  string `api:"httpmethod:POST"`
	_  string `api:"header:Content-Type:application/json"`
	ID string `api:"path:id"`
	NfirsNotificationApparatus
}

func (c *Client) PostNfirsNotificationsNumberIDApparatuses(ctx context.Context, id string, apparatus NfirsNotificationApparatus) error {
	input := PostNfirsNotificationsNumberIDApparatusesInput{
		ID:                         id,
		NfirsNotificationApparatus: apparatus,
	}
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("postnfirsnotificationsnumberidapparatuses: %w", err)
	}
	return nil
}

type PutNfirsNotificationsNumberIDApparatusesCodeIDInput struct {
	_           string `api:"httppath:/v1/nfirs-notifications/number/{id}/apparatuses/code/{apparatus_id}"`
	_           string `api:"httpmethod:PUT"`
	_           string `api:"header:Content-Type:application/json"`
	ID          string `api:"path:id"`
	ApparatusID string `api:"path:apparatus_id"`
	NfirsNotificationApparatus
}

func (c *Client) PutNfirsNotificationsNumberIDApparatusesCodeID(ctx context.Context, id string, apparatusID string, apparatus NfirsNotificationApparatus) error {
	input := PutNfirsNotificationsNumberIDApparatusesCodeIDInput{
		ID:                         id,
		ApparatusID:                apparatusID,
		NfirsNotificationApparatus: apparatus,
	}
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("putnfirsnotificationsnumberidapparatusescodeid: %w", err)
	}
	return nil
}

type DeleteNfirsNotificationsNumberIDApparatusesCodeIDInput struct {
	_           string `api:"httppath:/v1/nfirs-notifications/number/{id}/apparatuses/code/{apparatus_id}"`
	_           string `api:"httpmethod:DELETE"`
	ID          string `api:"path:id"`
	ApparatusID string `api:"path:apparatus_id"`
}

func (c *Client) DeleteNfirsNotificationsNumberIDApparatusesCodeID(ctx context.Context, id string, apparatusID string) error {
	input := DeleteNfirsNotificationsNumberIDApparatusesCodeIDInput{
		ID:          id,
		ApparatusID: apparatusID,
	}
	err := c.restClient.DoFull(ctx, input, nil, c.restOptions()...)
	if err != nil {
		return fmt.Errorf("deletenfirsnotificationsnumberidapparatusescodeid: %w", err)
	}
	return nil
}
