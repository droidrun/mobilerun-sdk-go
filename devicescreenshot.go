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
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// DeviceScreenshotService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDeviceScreenshotService] method instead.
type DeviceScreenshotService struct {
	options []option.RequestOption
}

// NewDeviceScreenshotService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewDeviceScreenshotService(opts ...option.RequestOption) (r DeviceScreenshotService) {
	r = DeviceScreenshotService{}
	r.options = opts
	return
}

// Saved screenshots, newest first. Pass nextCursor as cursor to retrieve the next
// page.
func (r *DeviceScreenshotService) List(ctx context.Context, deviceID string, query DeviceScreenshotListParams, opts ...option.RequestOption) (res *DeviceScreenshotListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if deviceID == "" {
		err = errors.New("missing required deviceId parameter")
		return nil, err
	}
	path := fmt.Sprintf("devices/%s/screenshots", url.PathEscape(deviceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Delete a device screenshot
func (r *DeviceScreenshotService) Delete(ctx context.Context, screenshotID string, body DeviceScreenshotDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.DeviceID == "" {
		err = errors.New("missing required deviceId parameter")
		return err
	}
	if screenshotID == "" {
		err = errors.New("missing required screenshotId parameter")
		return err
	}
	path := fmt.Sprintf("devices/%s/screenshots/%s", url.PathEscape(body.DeviceID), url.PathEscape(screenshotID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Captures the device screen and returns it as a PNG image. Pass save=true to
// store it as device media.
func (r *DeviceScreenshotService) Capture(ctx context.Context, deviceID string, params DeviceScreenshotCaptureParams, opts ...option.RequestOption) (res *string, err error) {
	if !param.IsOmitted(params.XDeviceDisplayID) {
		opts = append(opts, option.WithHeader("X-Device-Display-ID", fmt.Sprintf("%v", params.XDeviceDisplayID.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if deviceID == "" {
		err = errors.New("missing required deviceId parameter")
		return nil, err
	}
	path := fmt.Sprintf("devices/%s/screenshots", url.PathEscape(deviceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

// Redirects to a presigned PNG URL valid for 15 minutes.
func (r *DeviceScreenshotService) Image(ctx context.Context, screenshotID string, query DeviceScreenshotImageParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if query.DeviceID == "" {
		err = errors.New("missing required deviceId parameter")
		return err
	}
	if screenshotID == "" {
		err = errors.New("missing required screenshotId parameter")
		return err
	}
	path := fmt.Sprintf("devices/%s/screenshots/%s/image", url.PathEscape(query.DeviceID), url.PathEscape(screenshotID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, nil, opts...)
	return err
}

// Saved screenshots across all devices, newest first, including files whose device
// has been removed. Pass nextCursor as cursor to retrieve the next page.
func (r *DeviceScreenshotService) ListAll(ctx context.Context, query DeviceScreenshotListAllParams, opts ...option.RequestOption) (res *DeviceScreenshotListAllResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "devices/screenshots"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Captures a PNG and returns a confirmed File. Idempotency-Key is required. Size
// and retention limits are enforced by the files service. Deleting a recording
// also deletes its saved screenshots. A retry returns the same File. If an
// unuploaded capture has changed, use a new key to save the new screen.
func (r *DeviceScreenshotService) Save(ctx context.Context, deviceID string, params DeviceScreenshotSaveParams, opts ...option.RequestOption) (res *DeviceScreenshotSaveResponse, err error) {
	if !param.IsOmitted(params.XDeviceDisplayID) {
		opts = append(opts, option.WithHeader("X-Device-Display-ID", fmt.Sprintf("%v", params.XDeviceDisplayID.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if deviceID == "" {
		err = errors.New("missing required deviceId parameter")
		return nil, err
	}
	path := fmt.Sprintf("devices/%s/screenshots/save", url.PathEscape(deviceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type DeviceScreenshotListResponse struct {
	Items      []DeviceScreenshotListResponseItem `json:"items" api:"required"`
	NextCursor string                             `json:"nextCursor" api:"required"`
	// A URL to the JSON Schema for this object.
	Schema string `json:"$schema" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		NextCursor  respjson.Field
		Schema      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotListResponse) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotListResponseItem struct {
	ID         string    `json:"id" api:"required"`
	CapturedAt time.Time `json:"capturedAt" api:"required" format:"date-time"`
	DeviceID   string    `json:"deviceId" api:"required"`
	// Deprecated: file.expiresAt.
	//
	// Deprecated: deprecated
	ExpiresAt   time.Time                            `json:"expiresAt" api:"required" format:"date-time"`
	File        DeviceScreenshotListResponseItemFile `json:"file" api:"required"`
	RecordingID string                               `json:"recordingId" api:"required"`
	// Deprecated: file.sizeBytes.
	//
	// Deprecated: deprecated
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Deprecated: use file.id.
	//
	// Deprecated: deprecated
	FileID string `json:"fileId"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CapturedAt  respjson.Field
		DeviceID    respjson.Field
		ExpiresAt   respjson.Field
		File        respjson.Field
		RecordingID respjson.Field
		SizeBytes   respjson.Field
		FileID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotListResponseItem) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotListResponseItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotListResponseItemFile struct {
	ID         string                                         `json:"id" api:"required" format:"uuid"`
	AttachedTo DeviceScreenshotListResponseItemFileAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                                           `json:"billed" api:"required"`
	CreatedAt  time.Time                                      `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                                         `json:"createdBy" api:"required" format:"uuid"`
	// Whether the owner may delete this File through DELETE /files/{id}
	Deletable bool      `json:"deletable" api:"required"`
	DeletedAt time.Time `json:"deletedAt" api:"required" format:"date-time"`
	// Any of "expired", "user", "resource", "abandoned".
	DeleteReason string    `json:"deleteReason" api:"required"`
	ExpiresAt    time.Time `json:"expiresAt" api:"required" format:"date-time"`
	Filename     string    `json:"filename" api:"required"`
	Md5          string    `json:"md5" api:"required"`
	MimeType     string    `json:"mimeType" api:"required"`
	// Purpose name, see the purposes list.
	Purpose   string  `json:"purpose" api:"required"`
	Sha256    string  `json:"sha256" api:"required"`
	SizeBytes float64 `json:"sizeBytes" api:"required"`
	// Any of "user", "agent", "workflow", "system".
	Source string `json:"source" api:"required"`
	// Any of "pending", "ready", "deleting", "deleted".
	Status string `json:"status" api:"required"`
	URL    string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		AttachedTo   respjson.Field
		Billed       respjson.Field
		CreatedAt    respjson.Field
		CreatedBy    respjson.Field
		Deletable    respjson.Field
		DeletedAt    respjson.Field
		DeleteReason respjson.Field
		ExpiresAt    respjson.Field
		Filename     respjson.Field
		Md5          respjson.Field
		MimeType     respjson.Field
		Purpose      respjson.Field
		Sha256       respjson.Field
		SizeBytes    respjson.Field
		Source       respjson.Field
		Status       respjson.Field
		URL          respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotListResponseItemFile) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotListResponseItemFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotListResponseItemFileAttachedTo struct {
	ID   string `json:"id" api:"required"`
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotListResponseItemFileAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotListResponseItemFileAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotListAllResponse struct {
	Items      []DeviceScreenshotListAllResponseItem `json:"items" api:"required"`
	NextCursor string                                `json:"nextCursor" api:"required"`
	// A URL to the JSON Schema for this object.
	Schema string `json:"$schema" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		NextCursor  respjson.Field
		Schema      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotListAllResponse) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotListAllResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotListAllResponseItem struct {
	ID         string    `json:"id" api:"required"`
	CapturedAt time.Time `json:"capturedAt" api:"required" format:"date-time"`
	DeviceID   string    `json:"deviceId" api:"required"`
	// Deprecated: file.expiresAt.
	//
	// Deprecated: deprecated
	ExpiresAt   time.Time                               `json:"expiresAt" api:"required" format:"date-time"`
	File        DeviceScreenshotListAllResponseItemFile `json:"file" api:"required"`
	RecordingID string                                  `json:"recordingId" api:"required"`
	// Deprecated: file.sizeBytes.
	//
	// Deprecated: deprecated
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Deprecated: use file.id.
	//
	// Deprecated: deprecated
	FileID string `json:"fileId"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		CapturedAt  respjson.Field
		DeviceID    respjson.Field
		ExpiresAt   respjson.Field
		File        respjson.Field
		RecordingID respjson.Field
		SizeBytes   respjson.Field
		FileID      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotListAllResponseItem) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotListAllResponseItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotListAllResponseItemFile struct {
	ID         string                                            `json:"id" api:"required" format:"uuid"`
	AttachedTo DeviceScreenshotListAllResponseItemFileAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                                              `json:"billed" api:"required"`
	CreatedAt  time.Time                                         `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                                            `json:"createdBy" api:"required" format:"uuid"`
	// Whether the owner may delete this File through DELETE /files/{id}
	Deletable bool      `json:"deletable" api:"required"`
	DeletedAt time.Time `json:"deletedAt" api:"required" format:"date-time"`
	// Any of "expired", "user", "resource", "abandoned".
	DeleteReason string    `json:"deleteReason" api:"required"`
	ExpiresAt    time.Time `json:"expiresAt" api:"required" format:"date-time"`
	Filename     string    `json:"filename" api:"required"`
	Md5          string    `json:"md5" api:"required"`
	MimeType     string    `json:"mimeType" api:"required"`
	// Purpose name, see the purposes list.
	Purpose   string  `json:"purpose" api:"required"`
	Sha256    string  `json:"sha256" api:"required"`
	SizeBytes float64 `json:"sizeBytes" api:"required"`
	// Any of "user", "agent", "workflow", "system".
	Source string `json:"source" api:"required"`
	// Any of "pending", "ready", "deleting", "deleted".
	Status string `json:"status" api:"required"`
	URL    string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		AttachedTo   respjson.Field
		Billed       respjson.Field
		CreatedAt    respjson.Field
		CreatedBy    respjson.Field
		Deletable    respjson.Field
		DeletedAt    respjson.Field
		DeleteReason respjson.Field
		ExpiresAt    respjson.Field
		Filename     respjson.Field
		Md5          respjson.Field
		MimeType     respjson.Field
		Purpose      respjson.Field
		Sha256       respjson.Field
		SizeBytes    respjson.Field
		Source       respjson.Field
		Status       respjson.Field
		URL          respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotListAllResponseItemFile) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotListAllResponseItemFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotListAllResponseItemFileAttachedTo struct {
	ID   string `json:"id" api:"required"`
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotListAllResponseItemFileAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotListAllResponseItemFileAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotSaveResponse struct {
	ID         string                                 `json:"id" api:"required" format:"uuid"`
	AttachedTo DeviceScreenshotSaveResponseAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                                   `json:"billed" api:"required"`
	CreatedAt  time.Time                              `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                                 `json:"createdBy" api:"required" format:"uuid"`
	// Whether the owner may delete this File through DELETE /files/{id}
	Deletable bool      `json:"deletable" api:"required"`
	DeletedAt time.Time `json:"deletedAt" api:"required" format:"date-time"`
	// Any of "expired", "user", "resource", "abandoned".
	DeleteReason DeviceScreenshotSaveResponseDeleteReason `json:"deleteReason" api:"required"`
	ExpiresAt    time.Time                                `json:"expiresAt" api:"required" format:"date-time"`
	Filename     string                                   `json:"filename" api:"required"`
	Md5          string                                   `json:"md5" api:"required"`
	MimeType     string                                   `json:"mimeType" api:"required"`
	// Purpose name, see the purposes list.
	Purpose   string  `json:"purpose" api:"required"`
	Sha256    string  `json:"sha256" api:"required"`
	SizeBytes float64 `json:"sizeBytes" api:"required"`
	// Any of "user", "agent", "workflow", "system".
	Source DeviceScreenshotSaveResponseSource `json:"source" api:"required"`
	// Any of "pending", "ready", "deleting", "deleted".
	Status DeviceScreenshotSaveResponseStatus `json:"status" api:"required"`
	URL    string                             `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		AttachedTo   respjson.Field
		Billed       respjson.Field
		CreatedAt    respjson.Field
		CreatedBy    respjson.Field
		Deletable    respjson.Field
		DeletedAt    respjson.Field
		DeleteReason respjson.Field
		ExpiresAt    respjson.Field
		Filename     respjson.Field
		Md5          respjson.Field
		MimeType     respjson.Field
		Purpose      respjson.Field
		Sha256       respjson.Field
		SizeBytes    respjson.Field
		Source       respjson.Field
		Status       respjson.Field
		URL          respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotSaveResponse) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotSaveResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotSaveResponseAttachedTo struct {
	ID   string `json:"id" api:"required"`
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceScreenshotSaveResponseAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *DeviceScreenshotSaveResponseAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceScreenshotSaveResponseDeleteReason string

const (
	DeviceScreenshotSaveResponseDeleteReasonExpired   DeviceScreenshotSaveResponseDeleteReason = "expired"
	DeviceScreenshotSaveResponseDeleteReasonUser      DeviceScreenshotSaveResponseDeleteReason = "user"
	DeviceScreenshotSaveResponseDeleteReasonResource  DeviceScreenshotSaveResponseDeleteReason = "resource"
	DeviceScreenshotSaveResponseDeleteReasonAbandoned DeviceScreenshotSaveResponseDeleteReason = "abandoned"
)

type DeviceScreenshotSaveResponseSource string

const (
	DeviceScreenshotSaveResponseSourceUser     DeviceScreenshotSaveResponseSource = "user"
	DeviceScreenshotSaveResponseSourceAgent    DeviceScreenshotSaveResponseSource = "agent"
	DeviceScreenshotSaveResponseSourceWorkflow DeviceScreenshotSaveResponseSource = "workflow"
	DeviceScreenshotSaveResponseSourceSystem   DeviceScreenshotSaveResponseSource = "system"
)

type DeviceScreenshotSaveResponseStatus string

const (
	DeviceScreenshotSaveResponseStatusPending  DeviceScreenshotSaveResponseStatus = "pending"
	DeviceScreenshotSaveResponseStatusReady    DeviceScreenshotSaveResponseStatus = "ready"
	DeviceScreenshotSaveResponseStatusDeleting DeviceScreenshotSaveResponseStatus = "deleting"
	DeviceScreenshotSaveResponseStatusDeleted  DeviceScreenshotSaveResponseStatus = "deleted"
)

type DeviceScreenshotListParams struct {
	Cursor param.Opt[string] `query:"cursor,omitzero" json:"-"`
	Limit  param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [DeviceScreenshotListParams]'s query parameters as
// `url.Values`.
func (r DeviceScreenshotListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type DeviceScreenshotDeleteParams struct {
	DeviceID string `path:"deviceId" api:"required" json:"-"`
	paramObj
}

type DeviceScreenshotCaptureParams struct {
	HideOverlay param.Opt[bool] `query:"hideOverlay,omitzero" json:"-"`
	// Store the screenshot as device media: in the owner's active recording, or
	// standalone for 7 days. Without save=true nothing is stored. The PNG response is
	// unchanged; X-Screenshot-Saved reports whether it was stored.
	Save             param.Opt[bool]  `query:"save,omitzero" json:"-"`
	XDeviceDisplayID param.Opt[int64] `header:"X-Device-Display-ID,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [DeviceScreenshotCaptureParams]'s query parameters as
// `url.Values`.
func (r DeviceScreenshotCaptureParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type DeviceScreenshotImageParams struct {
	DeviceID string `path:"deviceId" api:"required" json:"-"`
	paramObj
}

type DeviceScreenshotListAllParams struct {
	Cursor   param.Opt[string] `query:"cursor,omitzero" json:"-"`
	DeviceID param.Opt[string] `query:"deviceId,omitzero" format:"uuid" json:"-"`
	Limit    param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [DeviceScreenshotListAllParams]'s query parameters as
// `url.Values`.
func (r DeviceScreenshotListAllParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type DeviceScreenshotSaveParams struct {
	HideOverlay param.Opt[bool] `query:"hideOverlay,omitzero" json:"-"`
	// Active recording retention overrides this value.
	RetentionDays    param.Opt[int64] `json:"retentionDays,omitzero"`
	XDeviceDisplayID param.Opt[int64] `header:"X-Device-Display-ID,omitzero" json:"-"`
	paramObj
}

func (r DeviceScreenshotSaveParams) MarshalJSON() (data []byte, err error) {
	type shadow DeviceScreenshotSaveParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeviceScreenshotSaveParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// URLQuery serializes [DeviceScreenshotSaveParams]'s query parameters as
// `url.Values`.
func (r DeviceScreenshotSaveParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
