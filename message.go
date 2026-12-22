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

// MessageService contains methods and other services that help with interacting
// with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMessageService] method instead.
type MessageService struct {
	options       []option.RequestOption
	Conversations MessageConversationService
}

// NewMessageService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewMessageService(opts ...option.RequestOption) (r MessageService) {
	r = MessageService{}
	r.options = opts
	r.Conversations = NewMessageConversationService(opts...)
	return
}

// Returns one message. For an outbound message that is not yet final, the status
// may be refreshed once (at most every 30 s) before it is returned; a failed
// refresh returns the stored message.
func (r *MessageService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *MessageGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("numbers/messages/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Lists SMS messages newest first, with filters for direction, eSIM, phone number,
// status, and conversation.
func (r *MessageService) List(ctx context.Context, query MessageListParams, opts ...option.RequestOption) (res *pagination.Page[PublicMessageRow], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "numbers/messages"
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

// Lists SMS messages newest first, with filters for direction, eSIM, phone number,
// status, and conversation.
func (r *MessageService) ListAutoPaging(ctx context.Context, query MessageListParams, opts ...option.RequestOption) *pagination.PageAutoPager[PublicMessageRow] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

type PublicMessageRow struct {
	ID string `json:"id" api:"required" format:"uuid"`
	// The message a reaction targets; null when it is not a reaction or that message
	// is not stored.
	AssociatedMessageID string `json:"associatedMessageId" api:"required" format:"uuid"`
	Body                string `json:"body" api:"required"`
	// Channel the message came over, as reported by the phone or line; null when
	// unknown.
	//
	// Any of "sms", "rcs", "imessage".
	Channel        PublicMessageRowChannel        `json:"channel" api:"required"`
	Classification PublicMessageRowClassification `json:"classification" api:"required"`
	CreatedAt      time.Time                      `json:"createdAt" api:"required" format:"date-time"`
	// Progress of a requested delete; `null` when no delete was requested.
	Deletion       MessageDeletion `json:"deletion" api:"required"`
	DeliveryStatus string          `json:"deliveryStatus" api:"required"`
	DetectedSender string          `json:"detectedSender" api:"required"`
	// Any of "inbound", "outbound".
	Direction PublicMessageRowDirection `json:"direction" api:"required"`
	// When the message was last edited on the phone; null when never edited.
	EditedAt time.Time `json:"editedAt" api:"required" format:"date-time"`
	EsimID   string    `json:"esimId" api:"required" format:"uuid"`
	// Whether the phone reports attachments on the message; null when unknown.
	HasAttachments bool `json:"hasAttachments" api:"required"`
	// message, or reaction (tapback, emoji) to the message in associatedMessageId.
	//
	// Any of "message", "reaction".
	Kind       PublicMessageRowKind `json:"kind" api:"required"`
	OccurredAt time.Time            `json:"occurredAt" api:"required" format:"date-time"`
	PeerKey    string               `json:"peerKey" api:"required"`
	// The other party: sender for inbound, recipient for outbound. A phone number, a
	// sender ID (short code or name), or an e-mail address (iMessage). null when
	// unknown.
	PeerNumber   string `json:"peerNumber" api:"required"`
	ProviderCode string `json:"providerCode" api:"required"`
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
	Status PublicMessageRowStatus `json:"status" api:"required"`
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
		ProviderCode        respjson.Field
		ReplyToMessageID    respjson.Field
		RetractedAt         respjson.Field
		Status              respjson.Field
		ThreadRef           respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PublicMessageRow) RawJSON() string { return r.JSON.raw }
func (r *PublicMessageRow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Channel the message came over, as reported by the phone or line; null when
// unknown.
type PublicMessageRowChannel string

const (
	PublicMessageRowChannelSMS      PublicMessageRowChannel = "sms"
	PublicMessageRowChannelRcs      PublicMessageRowChannel = "rcs"
	PublicMessageRowChannelImessage PublicMessageRowChannel = "imessage"
)

type PublicMessageRowClassification struct {
	Spam bool `json:"spam" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Spam        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r PublicMessageRowClassification) RawJSON() string { return r.JSON.raw }
func (r *PublicMessageRowClassification) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type PublicMessageRowDirection string

const (
	PublicMessageRowDirectionInbound  PublicMessageRowDirection = "inbound"
	PublicMessageRowDirectionOutbound PublicMessageRowDirection = "outbound"
)

// message, or reaction (tapback, emoji) to the message in associatedMessageId.
type PublicMessageRowKind string

const (
	PublicMessageRowKindMessage  PublicMessageRowKind = "message"
	PublicMessageRowKindReaction PublicMessageRowKind = "reaction"
)

// Message status. Outbound messages move queued → sending → sent, or end at
// failed. `sent` means the mobile network accepted the message and is the final
// success status. `delivered` and `sent_unconfirmed` are kept for compatibility;
// current lines return no carrier delivery report, so neither is emitted.
type PublicMessageRowStatus string

const (
	PublicMessageRowStatusReceived        PublicMessageRowStatus = "received"
	PublicMessageRowStatusQueued          PublicMessageRowStatus = "queued"
	PublicMessageRowStatusClaimed         PublicMessageRowStatus = "claimed"
	PublicMessageRowStatusSending         PublicMessageRowStatus = "sending"
	PublicMessageRowStatusSent            PublicMessageRowStatus = "sent"
	PublicMessageRowStatusSentUnconfirmed PublicMessageRowStatus = "sent_unconfirmed"
	PublicMessageRowStatusDelivered       PublicMessageRowStatus = "delivered"
	PublicMessageRowStatusFailed          PublicMessageRowStatus = "failed"
)

type MessageGetResponse struct {
	Data PublicMessageRow `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MessageGetResponse) RawJSON() string { return r.JSON.raw }
func (r *MessageGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MessageListParams struct {
	EsimID     param.Opt[string] `query:"esimId,omitzero" format:"uuid" json:"-"`
	NumberID   param.Opt[string] `query:"numberId,omitzero" format:"uuid" json:"-"`
	Page       param.Opt[int64]  `query:"page,omitzero" json:"-"`
	PageSize   param.Opt[int64]  `query:"pageSize,omitzero" json:"-"`
	PeerKey    param.Opt[string] `query:"peerKey,omitzero" json:"-"`
	PeerNumber param.Opt[string] `query:"peerNumber,omitzero" json:"-"`
	// Any of "all", "inbound", "outbound".
	Direction MessageListParamsDirection `query:"direction,omitzero" json:"-"`
	// Filter by message status. `delivered` and `sent_unconfirmed` are kept for
	// compatibility and are not emitted on current lines.
	//
	// Any of "all", "received", "queued", "claimed", "sending", "sent",
	// "sent_unconfirmed", "delivered", "failed".
	Status MessageListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MessageListParams]'s query parameters as `url.Values`.
func (r MessageListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type MessageListParamsDirection string

const (
	MessageListParamsDirectionAll      MessageListParamsDirection = "all"
	MessageListParamsDirectionInbound  MessageListParamsDirection = "inbound"
	MessageListParamsDirectionOutbound MessageListParamsDirection = "outbound"
)

// Filter by message status. `delivered` and `sent_unconfirmed` are kept for
// compatibility and are not emitted on current lines.
type MessageListParamsStatus string

const (
	MessageListParamsStatusAll             MessageListParamsStatus = "all"
	MessageListParamsStatusReceived        MessageListParamsStatus = "received"
	MessageListParamsStatusQueued          MessageListParamsStatus = "queued"
	MessageListParamsStatusClaimed         MessageListParamsStatus = "claimed"
	MessageListParamsStatusSending         MessageListParamsStatus = "sending"
	MessageListParamsStatusSent            MessageListParamsStatus = "sent"
	MessageListParamsStatusSentUnconfirmed MessageListParamsStatus = "sent_unconfirmed"
	MessageListParamsStatusDelivered       MessageListParamsStatus = "delivered"
	MessageListParamsStatusFailed          MessageListParamsStatus = "failed"
)
