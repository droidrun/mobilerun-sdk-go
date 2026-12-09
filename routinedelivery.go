// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// RoutineDeliveryService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRoutineDeliveryService] method instead.
type RoutineDeliveryService struct {
	options []option.RequestOption
}

// NewRoutineDeliveryService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewRoutineDeliveryService(opts ...option.RequestOption) (r RoutineDeliveryService) {
	r = RoutineDeliveryService{}
	r.options = opts
	return
}

// Return the routine's global run rule: where a run delivers its artifacts, which
// kinds (output, screenshot, recording, log), their formats, storage and
// retention. `data` is null when the routine delivers nothing. The allowed values
// are listed by GET /flows/{flowId}/delivery-options. Returns 404 if the flow does
// not exist.
func (r *RoutineDeliveryService) Get(ctx context.Context, flowID string, opts ...option.RequestOption) (res *RoutineDeliveryGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/delivery", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially update the routine's global run rule; omitted fields keep their value
// and arrays are replaced as a whole. `destination` is required while delivery is
// off, and `destination: null` switches delivery off, including the run log.
// Values the destination does not accept (see GET
// /flows/{flowId}/delivery-options) are refused with `delivery_invalid`, like the
// `delivery` field of PATCH /flows/{flowId}, which maps onto the same rule.
// Returns 404 if the flow does not exist.
func (r *RoutineDeliveryService) Update(ctx context.Context, flowID string, body RoutineDeliveryUpdateParams, opts ...option.RequestOption) (res *RoutineDeliveryUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/delivery", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Return the recording/delivery readiness for a flow (recording mode, whether
// delivery can include the recording, whether a files.upload action exists, the
// first direct OneDrive/Google Drive upload step if any) plus, per destination,
// whether the flow owner has an active connection. Returns 404 if the flow does
// not exist.
func (r *RoutineDeliveryService) Options(ctx context.Context, flowID string, opts ...option.RequestOption) (res *RoutineDeliveryOptionsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/delivery-options", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type RoutineDeliveryGetResponse struct {
	Data RoutineDeliveryGetResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryGetResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryGetResponseData struct {
	// The folder a run delivers to while `folder` is null, null when the destination
	// needs none. Each run saves into `{folder}/runs/<runId>/`, a batch run into
	// `{folder}/batches/<batchId>/runs/<runId>/`.
	DefaultFolder string `json:"defaultFolder" api:"required"`
	// Any of "mobilerun", "one_drive", "google_drive".
	Destination string `json:"destination" api:"required"`
	// Absolute destination folder, null when none is set. May use the {{meta.<name>}}
	// and {{event.payload.<field>}} placeholders of the flow delivery folder.
	Folder string `json:"folder" api:"required"`
	// Any of "files", "zip".
	Formats []string `json:"formats" api:"required"`
	// Run artifacts to deliver: files.upload outputs, screenshots, recording and run
	// log.
	//
	// Any of "output", "screenshot", "recording", "log".
	Include           []string `json:"include" api:"required"`
	RecordingFilename string   `json:"recordingFilename" api:"required"`
	// "forever", or {"days": N} for a copy kept in Mobilerun files.
	Retention RoutineDeliveryGetResponseDataRetentionUnion `json:"retention" api:"required"`
	// Any of "copy", "link".
	Storage string `json:"storage" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultFolder     respjson.Field
		Destination       respjson.Field
		Folder            respjson.Field
		Formats           respjson.Field
		Include           respjson.Field
		RecordingFilename respjson.Field
		Retention         respjson.Field
		Storage           respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryGetResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryGetResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// RoutineDeliveryGetResponseDataRetentionUnion contains all possible properties
// and values from [string], [RoutineDeliveryGetResponseDataRetentionDays].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfRoutineDeliveryGetResponseDataRetentionString]
type RoutineDeliveryGetResponseDataRetentionUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfRoutineDeliveryGetResponseDataRetentionString string `json:",inline"`
	// This field is from variant [RoutineDeliveryGetResponseDataRetentionDays].
	Days int64 `json:"days"`
	JSON struct {
		OfRoutineDeliveryGetResponseDataRetentionString respjson.Field
		Days                                            respjson.Field
		raw                                             string
	} `json:"-"`
}

func (u RoutineDeliveryGetResponseDataRetentionUnion) AsRoutineDeliveryGetResponseDataRetentionString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u RoutineDeliveryGetResponseDataRetentionUnion) AsRoutineDeliveryGetResponseDataRetentionDays() (v RoutineDeliveryGetResponseDataRetentionDays) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u RoutineDeliveryGetResponseDataRetentionUnion) RawJSON() string { return u.JSON.raw }

func (r *RoutineDeliveryGetResponseDataRetentionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryGetResponseDataRetentionString string

const (
	RoutineDeliveryGetResponseDataRetentionStringForever RoutineDeliveryGetResponseDataRetentionString = "forever"
)

type RoutineDeliveryGetResponseDataRetentionDays struct {
	Days int64 `json:"days" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Days        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryGetResponseDataRetentionDays) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryGetResponseDataRetentionDays) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryUpdateResponse struct {
	Data RoutineDeliveryUpdateResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryUpdateResponseData struct {
	// The folder a run delivers to while `folder` is null, null when the destination
	// needs none. Each run saves into `{folder}/runs/<runId>/`, a batch run into
	// `{folder}/batches/<batchId>/runs/<runId>/`.
	DefaultFolder string `json:"defaultFolder" api:"required"`
	// Any of "mobilerun", "one_drive", "google_drive".
	Destination string `json:"destination" api:"required"`
	// Absolute destination folder, null when none is set. May use the {{meta.<name>}}
	// and {{event.payload.<field>}} placeholders of the flow delivery folder.
	Folder string `json:"folder" api:"required"`
	// Any of "files", "zip".
	Formats []string `json:"formats" api:"required"`
	// Run artifacts to deliver: files.upload outputs, screenshots, recording and run
	// log.
	//
	// Any of "output", "screenshot", "recording", "log".
	Include           []string `json:"include" api:"required"`
	RecordingFilename string   `json:"recordingFilename" api:"required"`
	// "forever", or {"days": N} for a copy kept in Mobilerun files.
	Retention RoutineDeliveryUpdateResponseDataRetentionUnion `json:"retention" api:"required"`
	// Any of "copy", "link".
	Storage string `json:"storage" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultFolder     respjson.Field
		Destination       respjson.Field
		Folder            respjson.Field
		Formats           respjson.Field
		Include           respjson.Field
		RecordingFilename respjson.Field
		Retention         respjson.Field
		Storage           respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryUpdateResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryUpdateResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// RoutineDeliveryUpdateResponseDataRetentionUnion contains all possible properties
// and values from [string], [RoutineDeliveryUpdateResponseDataRetentionDays].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfRoutineDeliveryUpdateResponseDataRetentionString]
type RoutineDeliveryUpdateResponseDataRetentionUnion struct {
	// This field will be present if the value is a [string] instead of an object.
	OfRoutineDeliveryUpdateResponseDataRetentionString string `json:",inline"`
	// This field is from variant [RoutineDeliveryUpdateResponseDataRetentionDays].
	Days int64 `json:"days"`
	JSON struct {
		OfRoutineDeliveryUpdateResponseDataRetentionString respjson.Field
		Days                                               respjson.Field
		raw                                                string
	} `json:"-"`
}

func (u RoutineDeliveryUpdateResponseDataRetentionUnion) AsRoutineDeliveryUpdateResponseDataRetentionString() (v string) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u RoutineDeliveryUpdateResponseDataRetentionUnion) AsRoutineDeliveryUpdateResponseDataRetentionDays() (v RoutineDeliveryUpdateResponseDataRetentionDays) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u RoutineDeliveryUpdateResponseDataRetentionUnion) RawJSON() string { return u.JSON.raw }

func (r *RoutineDeliveryUpdateResponseDataRetentionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryUpdateResponseDataRetentionString string

const (
	RoutineDeliveryUpdateResponseDataRetentionStringForever RoutineDeliveryUpdateResponseDataRetentionString = "forever"
)

type RoutineDeliveryUpdateResponseDataRetentionDays struct {
	Days int64 `json:"days" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Days        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryUpdateResponseDataRetentionDays) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryUpdateResponseDataRetentionDays) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryOptionsResponse struct {
	Data RoutineDeliveryOptionsResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryOptionsResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryOptionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryOptionsResponseData struct {
	CanDeliverRecording bool `json:"canDeliverRecording" api:"required"`
	// Delivery destinations in their canonical order.
	Destinations     []RoutineDeliveryOptionsResponseDataDestination    `json:"destinations" api:"required"`
	DirectUploadStep RoutineDeliveryOptionsResponseDataDirectUploadStep `json:"directUploadStep" api:"required"`
	HasFilesUpload   bool                                               `json:"hasFilesUpload" api:"required"`
	// Any of "off", "flow", "selected_steps".
	RecordingMode string `json:"recordingMode" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CanDeliverRecording respjson.Field
		Destinations        respjson.Field
		DirectUploadStep    respjson.Field
		HasFilesUpload      respjson.Field
		RecordingMode       respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryOptionsResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryOptionsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryOptionsResponseDataDestination struct {
	// Any of "connected", "not_connected", "expired", "unknown".
	Connection string `json:"connection" api:"required"`
	ConnectKey string `json:"connectKey" api:"required"`
	// The folder a rule without one delivers to here, null when the destination needs
	// none. Render it; do not compute it. Each run saves into
	// `{folder}/runs/<runId>/`, a batch run into
	// `{folder}/batches/<batchId>/runs/<runId>/`.
	DefaultFolder string `json:"defaultFolder" api:"required"`
	// Formats the destination accepts.
	//
	// Any of "files", "zip".
	Formats []string `json:"formats" api:"required"`
	IconURL string   `json:"iconUrl" api:"required" format:"uri"`
	// Run artifacts the routine can deliver here. Render these; do not hard-code them.
	//
	// Any of "output", "screenshot", "recording", "log".
	Include []string `json:"include" api:"required"`
	// Any of "mobilerun", "one_drive", "google_drive".
	Key string `json:"key" api:"required"`
	// Per include kind, the packaging it can be delivered in here. A rule is refused
	// when its packaging is outside the values of any kind it includes.
	Kinds []RoutineDeliveryOptionsResponseDataDestinationKind `json:"kinds" api:"required"`
	Label string                                              `json:"label" api:"required"`
	// Retention modes the destination accepts: keep forever, or for a number of days.
	//
	// Any of "forever", "days".
	Retention []string `json:"retention" api:"required"`
	// Storage modes accepted here.
	//
	// Any of "copy", "link".
	Storage []string `json:"storage" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Connection    respjson.Field
		ConnectKey    respjson.Field
		DefaultFolder respjson.Field
		Formats       respjson.Field
		IconURL       respjson.Field
		Include       respjson.Field
		Key           respjson.Field
		Kinds         respjson.Field
		Label         respjson.Field
		Retention     respjson.Field
		Storage       respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryOptionsResponseDataDestination) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryOptionsResponseDataDestination) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryOptionsResponseDataDestinationKind struct {
	// Any of "files", "zip".
	Formats []string `json:"formats" api:"required"`
	// Any of "output", "screenshot", "recording", "log".
	Kind string `json:"kind" api:"required"`
	// Any of "forever", "days".
	Retention []string `json:"retention" api:"required"`
	// Any of "copy", "link".
	Storage []string `json:"storage" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Formats     respjson.Field
		Kind        respjson.Field
		Retention   respjson.Field
		Storage     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryOptionsResponseDataDestinationKind) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryOptionsResponseDataDestinationKind) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryOptionsResponseDataDirectUploadStep struct {
	FlowActionID string `json:"flowActionId" api:"required" format:"uuid"`
	Name         string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FlowActionID respjson.Field
		Name         respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeliveryOptionsResponseDataDirectUploadStep) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeliveryOptionsResponseDataDirectUploadStep) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryUpdateParams struct {
	Folder            param.Opt[string] `json:"folder,omitzero"`
	RecordingFilename param.Opt[string] `json:"recordingFilename,omitzero"`
	// Any of "mobilerun", "one_drive", "google_drive".
	Destination RoutineDeliveryUpdateParamsDestination `json:"destination,omitzero"`
	// Any of "files", "zip".
	Formats []string `json:"formats,omitzero"`
	// Any of "output", "screenshot", "recording", "log".
	Include   []string                                  `json:"include,omitzero"`
	Retention RoutineDeliveryUpdateParamsRetentionUnion `json:"retention,omitzero"`
	// Any of "copy", "link".
	Storage RoutineDeliveryUpdateParamsStorage `json:"storage,omitzero"`
	paramObj
}

func (r RoutineDeliveryUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineDeliveryUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineDeliveryUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryUpdateParamsDestination string

const (
	RoutineDeliveryUpdateParamsDestinationMobilerun   RoutineDeliveryUpdateParamsDestination = "mobilerun"
	RoutineDeliveryUpdateParamsDestinationOneDrive    RoutineDeliveryUpdateParamsDestination = "one_drive"
	RoutineDeliveryUpdateParamsDestinationGoogleDrive RoutineDeliveryUpdateParamsDestination = "google_drive"
)

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type RoutineDeliveryUpdateParamsRetentionUnion struct {
	// Check if union is this variant with
	// !param.IsOmitted(union.OfRoutineDeliveryUpdatesRetentionString)
	OfRoutineDeliveryUpdatesRetentionString param.Opt[string]                         `json:",omitzero,inline"`
	OfRoutineDeliveryUpdatesRetentionDays   *RoutineDeliveryUpdateParamsRetentionDays `json:",omitzero,inline"`
	paramUnion
}

func (u RoutineDeliveryUpdateParamsRetentionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfRoutineDeliveryUpdatesRetentionString, u.OfRoutineDeliveryUpdatesRetentionDays)
}
func (u *RoutineDeliveryUpdateParamsRetentionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

type RoutineDeliveryUpdateParamsRetentionString string

const (
	RoutineDeliveryUpdateParamsRetentionStringForever RoutineDeliveryUpdateParamsRetentionString = "forever"
)

// The property Days is required.
type RoutineDeliveryUpdateParamsRetentionDays struct {
	Days int64 `json:"days" api:"required"`
	paramObj
}

func (r RoutineDeliveryUpdateParamsRetentionDays) MarshalJSON() (data []byte, err error) {
	type shadow RoutineDeliveryUpdateParamsRetentionDays
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineDeliveryUpdateParamsRetentionDays) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDeliveryUpdateParamsStorage string

const (
	RoutineDeliveryUpdateParamsStorageCopy RoutineDeliveryUpdateParamsStorage = "copy"
	RoutineDeliveryUpdateParamsStorageLink RoutineDeliveryUpdateParamsStorage = "link"
)
