// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apiquery"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/pagination"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// NumberMessageService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewNumberMessageService] method instead.
type NumberMessageService struct {
	options []option.RequestOption
}

// NewNumberMessageService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewNumberMessageService(opts ...option.RequestOption) (r NumberMessageService) {
	r = NumberMessageService{}
	r.options = opts
	return
}

// Returns SMS messages on the number, inbound and outbound, scoped to the
// authenticated user. Newest first. Messages stay with the number across device
// switches.
func (r *NumberMessageService) List(ctx context.Context, id string, query NumberMessageListParams, opts ...option.RequestOption) (res *pagination.Page[NumberMessageListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("numbers/phones/%s/messages", id)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Returns SMS messages on the number, inbound and outbound, scoped to the
// authenticated user. Newest first. Messages stay with the number across device
// switches.
func (r *NumberMessageService) ListAutoPaging(ctx context.Context, id string, query NumberMessageListParams, opts ...option.RequestOption) *pagination.PageAutoPager[NumberMessageListResponse] {
	return pagination.NewPageAutoPager(r.List(ctx, id, query, opts...))
}

// Deletes one of the caller's messages. Inbound messages received on a BYO phone
// are also removed from that phone; this takes one to three minutes, so the call
// returns 202 and `deletion.state` shows the progress. A deleted message is no
// longer returned by any read. The sender's own phone is never affected.
func (r *NumberMessageService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (res *NumberMessageDeleteResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("numbers/messages/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Queues a message from one of the caller's numbers that can send. The recipient
// can be a phone number or, on numbers whose line is a phone that can address one,
// an e-mail address (an Apple ID, sent as iMessage). Replaying an Idempotency-Key
// with the same payload returns the original message, reusing it with a different
// payload returns 422. 409 capability_unavailable: this number cannot send right
// now. 422 invalid_recipient / unsupported_destination / body_too_long: the
// recipient or text does not fit the number. 429 daily_limit_reached: the rolling
// 24 h limit for the account is used up; 429 rate_limited: too many sends by the
// owner in a short window; 429 number_rate_limited: too many outbound sends from
// this number in the configured window (all sends from this number count,
// including those made on your behalf). 403 send_disabled: self-service SMS send
// is switched off; outbound_sms_not_granted: outbound SMS requires an admin grant.
func (r *NumberMessageService) Send(ctx context.Context, id string, body NumberMessageSendParams, opts ...option.RequestOption) (res *NumberMessageSendResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("numbers/phones/%s/messages", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Progress of a requested delete; `null` when no delete was requested.
type MessageDeletion struct {
	// `pending` while the message is being removed from the phone, `deleted` once it
	// is gone (a deleted message is no longer returned), `refused` when it could not
	// be removed (the message stays; call delete again to retry).
	//
	// Any of "pending", "deleted", "refused".
	State MessageDeletionState `json:"state" api:"required"`
	// Why the delete was refused. Set only when `state` is `refused`.
	//
	// Any of "ambiguous", "not_on_screen", "ui_changed", "unsupported_message",
	// "not_deleted", "device_unsupported", "device_not_found", "device_unavailable".
	Reason MessageDeletionReason `json:"reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		State       respjson.Field
		Reason      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageDeletion) RawJSON() string { return r.JSON.raw }
func (r *MessageDeletion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// `pending` while the message is being removed from the phone, `deleted` once it
// is gone (a deleted message is no longer returned), `refused` when it could not
// be removed (the message stays; call delete again to retry).
type MessageDeletionState string

const (
	MessageDeletionStatePending MessageDeletionState = "pending"
	MessageDeletionStateDeleted MessageDeletionState = "deleted"
	MessageDeletionStateRefused MessageDeletionState = "refused"
)

// Why the delete was refused. Set only when `state` is `refused`.
type MessageDeletionReason string

const (
	MessageDeletionReasonAmbiguous          MessageDeletionReason = "ambiguous"
	MessageDeletionReasonNotOnScreen        MessageDeletionReason = "not_on_screen"
	MessageDeletionReasonUiChanged          MessageDeletionReason = "ui_changed"
	MessageDeletionReasonUnsupportedMessage MessageDeletionReason = "unsupported_message"
	MessageDeletionReasonNotDeleted         MessageDeletionReason = "not_deleted"
	MessageDeletionReasonDeviceUnsupported  MessageDeletionReason = "device_unsupported"
	MessageDeletionReasonDeviceNotFound     MessageDeletionReason = "device_not_found"
	MessageDeletionReasonDeviceUnavailable  MessageDeletionReason = "device_unavailable"
)

type NumberMessageListResponse struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// The message a reaction targets; null when it is not a reaction or that message
	// is not stored.
	AssociatedMessageID string `json:"associatedMessageId" api:"required" format:"uuid"`
	Body                string `json:"body" api:"required"`
	// Channel the message came over, as reported by the phone or line; null when
	// unknown.
	//
	// Any of "sms", "rcs", "imessage".
	Channel        NumberMessageListResponseChannel        `json:"channel" api:"required"`
	Classification NumberMessageListResponseClassification `json:"classification" api:"required"`
	CreatedAt      time.Time                               `json:"createdAt" api:"required" format:"date-time"`
	// Progress of a requested delete; `null` when no delete was requested.
	Deletion       MessageDeletion `json:"deletion" api:"required"`
	DeliveryStatus string          `json:"deliveryStatus" api:"required"`
	DetectedSender string          `json:"detectedSender" api:"required"`
	// Any of "inbound", "outbound".
	Direction NumberMessageListResponseDirection `json:"direction" api:"required"`
	// When the message was last edited on the phone; null when never edited.
	EditedAt time.Time `json:"editedAt" api:"required" format:"date-time"`
	EsimID   string    `json:"esimId" api:"required" format:"uuid"`
	// Whether the phone reports attachments on the message; null when unknown.
	HasAttachments bool `json:"hasAttachments" api:"required"`
	// message, or reaction (tapback, emoji) to the message in associatedMessageId.
	//
	// Any of "message", "reaction".
	Kind       NumberMessageListResponseKind `json:"kind" api:"required"`
	OccurredAt time.Time                     `json:"occurredAt" api:"required" format:"date-time"`
	PeerKey    string                        `json:"peerKey" api:"required"`
	// The other party: sender for inbound, recipient for outbound. A phone number, a
	// sender ID (short code or name), or an e-mail address (iMessage). null when
	// unknown.
	PeerNumber string `json:"peerNumber" api:"required"`
	// The message this one replies to; null when it is not a reply or that message is
	// not stored.
	ReplyToMessageID string `json:"replyToMessageId" api:"required" format:"uuid"`
	// When the message was retracted on the phone; null when not retracted. The body
	// stays.
	RetractedAt time.Time `json:"retractedAt" api:"required" format:"date-time"`
	// Message status. Outbound messages move queued → sending → sent, or end at
	// failed. `sent` means the mobile network accepted the message and is the final
	// success status. `delivered` and `sent_unconfirmed` are kept for compatibility;
	// current lines return no carrier delivery report, so neither is emitted.
	//
	// Any of "received", "queued", "claimed", "sending", "sent", "sent_unconfirmed",
	// "delivered", "failed".
	Status NumberMessageListResponseStatus `json:"status" api:"required"`
	// The phone's own conversation id; only meaningful for messages of the same phone
	// line.
	ThreadRef string `json:"threadRef" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AssociatedMessageID respjson.Field
		Body                respjson.Field
		Channel             respjson.Field
		Classification      respjson.Field
		CreatedAt           respjson.Field
		Deletion            respjson.Field
		DeliveryStatus      respjson.Field
		DetectedSender      respjson.Field
		Direction           respjson.Field
		EditedAt            respjson.Field
		EsimID              respjson.Field
		HasAttachments      respjson.Field
		Kind                respjson.Field
		OccurredAt          respjson.Field
		PeerKey             respjson.Field
		PeerNumber          respjson.Field
		ReplyToMessageID    respjson.Field
		RetractedAt         respjson.Field
		Status              respjson.Field
		ThreadRef           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberMessageListResponse) RawJSON() string { return r.JSON.raw }
func (r *NumberMessageListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel the message came over, as reported by the phone or line; null when
// unknown.
type NumberMessageListResponseChannel string

const (
	NumberMessageListResponseChannelSMS      NumberMessageListResponseChannel = "sms"
	NumberMessageListResponseChannelRcs      NumberMessageListResponseChannel = "rcs"
	NumberMessageListResponseChannelImessage NumberMessageListResponseChannel = "imessage"
)

type NumberMessageListResponseClassification struct {
	Spam bool `json:"spam" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Spam        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberMessageListResponseClassification) RawJSON() string { return r.JSON.raw }
func (r *NumberMessageListResponseClassification) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberMessageListResponseDirection string

const (
	NumberMessageListResponseDirectionInbound  NumberMessageListResponseDirection = "inbound"
	NumberMessageListResponseDirectionOutbound NumberMessageListResponseDirection = "outbound"
)

// message, or reaction (tapback, emoji) to the message in associatedMessageId.
type NumberMessageListResponseKind string

const (
	NumberMessageListResponseKindMessage  NumberMessageListResponseKind = "message"
	NumberMessageListResponseKindReaction NumberMessageListResponseKind = "reaction"
)

// Message status. Outbound messages move queued → sending → sent, or end at
// failed. `sent` means the mobile network accepted the message and is the final
// success status. `delivered` and `sent_unconfirmed` are kept for compatibility;
// current lines return no carrier delivery report, so neither is emitted.
type NumberMessageListResponseStatus string

const (
	NumberMessageListResponseStatusReceived        NumberMessageListResponseStatus = "received"
	NumberMessageListResponseStatusQueued          NumberMessageListResponseStatus = "queued"
	NumberMessageListResponseStatusClaimed         NumberMessageListResponseStatus = "claimed"
	NumberMessageListResponseStatusSending         NumberMessageListResponseStatus = "sending"
	NumberMessageListResponseStatusSent            NumberMessageListResponseStatus = "sent"
	NumberMessageListResponseStatusSentUnconfirmed NumberMessageListResponseStatus = "sent_unconfirmed"
	NumberMessageListResponseStatusDelivered       NumberMessageListResponseStatus = "delivered"
	NumberMessageListResponseStatusFailed          NumberMessageListResponseStatus = "failed"
)

type NumberMessageDeleteResponse struct {
	Data PublicMessageRow `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberMessageDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *NumberMessageDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberMessageSendResponse struct {
	Data NumberMessageSendResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberMessageSendResponse) RawJSON() string { return r.JSON.raw }
func (r *NumberMessageSendResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberMessageSendResponseData struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// The message a reaction targets; null when it is not a reaction or that message
	// is not stored.
	AssociatedMessageID string `json:"associatedMessageId" api:"required" format:"uuid"`
	Body                string `json:"body" api:"required"`
	// Channel the message came over, as reported by the phone or line; null when
	// unknown.
	//
	// Any of "sms", "rcs", "imessage".
	Channel        string                                      `json:"channel" api:"required"`
	Classification NumberMessageSendResponseDataClassification `json:"classification" api:"required"`
	CreatedAt      time.Time                                   `json:"createdAt" api:"required" format:"date-time"`
	// Progress of a requested delete; `null` when no delete was requested.
	Deletion       MessageDeletion `json:"deletion" api:"required"`
	DeliveryStatus string          `json:"deliveryStatus" api:"required"`
	DetectedSender string          `json:"detectedSender" api:"required"`
	// Any of "inbound", "outbound".
	Direction string `json:"direction" api:"required"`
	// When the message was last edited on the phone; null when never edited.
	EditedAt time.Time `json:"editedAt" api:"required" format:"date-time"`
	EsimID   string    `json:"esimId" api:"required" format:"uuid"`
	// Whether the phone reports attachments on the message; null when unknown.
	HasAttachments bool `json:"hasAttachments" api:"required"`
	// message, or reaction (tapback, emoji) to the message in associatedMessageId.
	//
	// Any of "message", "reaction".
	Kind       string    `json:"kind" api:"required"`
	OccurredAt time.Time `json:"occurredAt" api:"required" format:"date-time"`
	PeerKey    string    `json:"peerKey" api:"required"`
	// The other party: sender for inbound, recipient for outbound. A phone number, a
	// sender ID (short code or name), or an e-mail address (iMessage). null when
	// unknown.
	PeerNumber string `json:"peerNumber" api:"required"`
	// The message this one replies to; null when it is not a reply or that message is
	// not stored.
	ReplyToMessageID string `json:"replyToMessageId" api:"required" format:"uuid"`
	// When the message was retracted on the phone; null when not retracted. The body
	// stays.
	RetractedAt time.Time `json:"retractedAt" api:"required" format:"date-time"`
	// Message status. Outbound messages move queued → sending → sent, or end at
	// failed. `sent` means the mobile network accepted the message and is the final
	// success status. `delivered` and `sent_unconfirmed` are kept for compatibility;
	// current lines return no carrier delivery report, so neither is emitted.
	//
	// Any of "received", "queued", "claimed", "sending", "sent", "sent_unconfirmed",
	// "delivered", "failed".
	Status string `json:"status" api:"required"`
	// The phone's own conversation id; only meaningful for messages of the same phone
	// line.
	ThreadRef string `json:"threadRef" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AssociatedMessageID respjson.Field
		Body                respjson.Field
		Channel             respjson.Field
		Classification      respjson.Field
		CreatedAt           respjson.Field
		Deletion            respjson.Field
		DeliveryStatus      respjson.Field
		DetectedSender      respjson.Field
		Direction           respjson.Field
		EditedAt            respjson.Field
		EsimID              respjson.Field
		HasAttachments      respjson.Field
		Kind                respjson.Field
		OccurredAt          respjson.Field
		PeerKey             respjson.Field
		PeerNumber          respjson.Field
		ReplyToMessageID    respjson.Field
		RetractedAt         respjson.Field
		Status              respjson.Field
		ThreadRef           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberMessageSendResponseData) RawJSON() string { return r.JSON.raw }
func (r *NumberMessageSendResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberMessageSendResponseDataClassification struct {
	Spam bool `json:"spam" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Spam        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r NumberMessageSendResponseDataClassification) RawJSON() string { return r.JSON.raw }
func (r *NumberMessageSendResponseDataClassification) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type NumberMessageListParams struct {
	Page     param.Opt[int64]     `query:"page,omitzero" json:"-"`
	PageSize param.Opt[int64]     `query:"pageSize,omitzero" json:"-"`
	Since    param.Opt[time.Time] `query:"since,omitzero" format:"date-time" json:"-"`
	// Any of "all", "inbound", "outbound".
	Direction NumberMessageListParamsDirection `query:"direction,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [NumberMessageListParams]'s query parameters as
// `url.Values`.
func (r NumberMessageListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type NumberMessageListParamsDirection string

const (
	NumberMessageListParamsDirectionAll      NumberMessageListParamsDirection = "all"
	NumberMessageListParamsDirectionInbound  NumberMessageListParamsDirection = "inbound"
	NumberMessageListParamsDirectionOutbound NumberMessageListParamsDirection = "outbound"
)

type NumberMessageSendParams struct {
	// SMS body text, up to 1600 characters (longer bodies are rejected with 400). A
	// number's own limit may be lower and is answered 422 body_too_long.
	Body string `json:"body" api:"required"`
	// Recipient: a phone number (E.164 or a US 10/11-digit number), or an e-mail
	// address (an Apple ID, sent as iMessage) on numbers whose line is a phone that
	// can address one. A phone that cannot ends the message as failed. Destinations
	// the number cannot send to are rejected with 422 unsupported_destination, other
	// values with 422 invalid_recipient.
	To string `json:"to" api:"required"`
	// Deprecated: best effort and ignored on most lines. Hosted SIM numbers return no
	// carrier delivery report, so their messages end at `sent` and no
	// `sms.send.delivered` event follows. Defaults to false.
	DeliveryReport param.Opt[bool] `json:"deliveryReport,omitzero"`
	paramObj
}

func (r NumberMessageSendParams) MarshalJSON() (data []byte, err error) {
	type shadow NumberMessageSendParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *NumberMessageSendParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
