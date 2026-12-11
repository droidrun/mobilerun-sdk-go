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

// FileService contains methods and other services that help with interacting with
// the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewFileService] method instead.
type FileService struct {
	options []option.RequestOption
}

// NewFileService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewFileService(opts ...option.RequestOption) (r FileService) {
	r = FileService{}
	r.options = opts
	return
}

// Get a file
func (r *FileService) Get(ctx context.Context, id string, opts ...option.RequestOption) (res *FileGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if id == "" {
		err = errors.New("missing required id parameter")
		return nil, err
	}
	path := fmt.Sprintf("files/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List files
func (r *FileService) List(ctx context.Context, query FileListParams, opts ...option.RequestOption) (res *FileListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "files"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Idempotent deletion of one file the owner may delete (see `deletable`);
// repeating returns 204. Object bytes are removed eventually.
func (r *FileService) Delete(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("files/%s", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// Download file contents
func (r *FileService) Contents(ctx context.Context, id string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if id == "" {
		err = errors.New("missing required id parameter")
		return err
	}
	path := fmt.Sprintf("files/%s/contents", id)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, nil, opts...)
	return err
}

// Get file usage
func (r *FileService) Usage(ctx context.Context, opts ...option.RequestOption) (res *FileUsageResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "files/usage"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type FileGetResponse struct {
	Data FileGetResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileGetResponse) RawJSON() string { return r.JSON.raw }
func (r *FileGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileGetResponseData struct {
	ID         string                        `json:"id" api:"required" format:"uuid"`
	AttachedTo FileGetResponseDataAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                          `json:"billed" api:"required"`
	CreatedAt  time.Time                     `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                        `json:"createdBy" api:"required" format:"uuid"`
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
func (r FileGetResponseData) RawJSON() string { return r.JSON.raw }
func (r *FileGetResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileGetResponseDataAttachedTo struct {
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
func (r FileGetResponseDataAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *FileGetResponseDataAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileListResponse struct {
	Data FileListResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileListResponse) RawJSON() string { return r.JSON.raw }
func (r *FileListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileListResponseData struct {
	Items      []FileListResponseDataItem `json:"items" api:"required"`
	NextCursor string                     `json:"nextCursor" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		NextCursor  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileListResponseData) RawJSON() string { return r.JSON.raw }
func (r *FileListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileListResponseDataItem struct {
	ID         string                             `json:"id" api:"required" format:"uuid"`
	AttachedTo FileListResponseDataItemAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                               `json:"billed" api:"required"`
	CreatedAt  time.Time                          `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                             `json:"createdBy" api:"required" format:"uuid"`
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
func (r FileListResponseDataItem) RawJSON() string { return r.JSON.raw }
func (r *FileListResponseDataItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileListResponseDataItemAttachedTo struct {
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
func (r FileListResponseDataItemAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *FileListResponseDataItemAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileUsageResponse struct {
	Data FileUsageResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileUsageResponse) RawJSON() string { return r.JSON.raw }
func (r *FileUsageResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileUsageResponseData struct {
	ByPurpose      map[string]FileUsageResponseDataByPurpose `json:"byPurpose" api:"required"`
	IncludedBytes  float64                                   `json:"includedBytes" api:"required"`
	MaxBytes       float64                                   `json:"maxBytes" api:"required"`
	OverageAllowed bool                                      `json:"overageAllowed" api:"required"`
	ReservedBytes  float64                                   `json:"reservedBytes" api:"required"`
	UsedBytes      float64                                   `json:"usedBytes" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ByPurpose      respjson.Field
		IncludedBytes  respjson.Field
		MaxBytes       respjson.Field
		OverageAllowed respjson.Field
		ReservedBytes  respjson.Field
		UsedBytes      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileUsageResponseData) RawJSON() string { return r.JSON.raw }
func (r *FileUsageResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileUsageResponseDataByPurpose struct {
	ReservedBytes float64 `json:"reservedBytes" api:"required"`
	UsedBytes     float64 `json:"usedBytes" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ReservedBytes respjson.Field
		UsedBytes     respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FileUsageResponseDataByPurpose) RawJSON() string { return r.JSON.raw }
func (r *FileUsageResponseDataByPurpose) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FileListParams struct {
	AttachedID   param.Opt[string] `query:"attachedId,omitzero" json:"-"`
	AttachedType param.Opt[string] `query:"attachedType,omitzero" json:"-"`
	Cursor       param.Opt[string] `query:"cursor,omitzero" json:"-"`
	Limit        param.Opt[int64]  `query:"limit,omitzero" json:"-"`
	// true: only Files whose purpose bills storage (gifted imports of such purposes
	// included); false: only Files of purposes that never bill. Absent: every purpose.
	//
	// Any of "true", "false".
	Billable FileListParamsBillable `query:"billable,omitzero" json:"-"`
	// Any of "agent_file", "routine_file", "routine_screenshot",
	// "routine_recording_video", "app_package", "app_icon", "store_screenshot",
	// "device_recording_video", "device_recording_trajectory", "device_screenshot",
	// "agent_screenshot", "task_screenshot", "task_ui_state", "task_gif",
	// "sandbox_script", "sandbox_run_output", "sandbox_run_log", "stream_feedback".
	Purpose FileListParamsPurpose `query:"purpose,omitzero" json:"-"`
	// Without status, deleted and deleting files are omitted.
	//
	// Any of "pending", "ready", "deleting", "deleted".
	Status FileListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [FileListParams]'s query parameters as `url.Values`.
func (r FileListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// true: only Files whose purpose bills storage (gifted imports of such purposes
// included); false: only Files of purposes that never bill. Absent: every purpose.
type FileListParamsBillable string

const (
	FileListParamsBillableTrue  FileListParamsBillable = "true"
	FileListParamsBillableFalse FileListParamsBillable = "false"
)

type FileListParamsPurpose string

const (
	FileListParamsPurposeAgentFile                 FileListParamsPurpose = "agent_file"
	FileListParamsPurposeRoutineFile               FileListParamsPurpose = "routine_file"
	FileListParamsPurposeRoutineScreenshot         FileListParamsPurpose = "routine_screenshot"
	FileListParamsPurposeRoutineRecordingVideo     FileListParamsPurpose = "routine_recording_video"
	FileListParamsPurposeAppPackage                FileListParamsPurpose = "app_package"
	FileListParamsPurposeAppIcon                   FileListParamsPurpose = "app_icon"
	FileListParamsPurposeStoreScreenshot           FileListParamsPurpose = "store_screenshot"
	FileListParamsPurposeDeviceRecordingVideo      FileListParamsPurpose = "device_recording_video"
	FileListParamsPurposeDeviceRecordingTrajectory FileListParamsPurpose = "device_recording_trajectory"
	FileListParamsPurposeDeviceScreenshot          FileListParamsPurpose = "device_screenshot"
	FileListParamsPurposeAgentScreenshot           FileListParamsPurpose = "agent_screenshot"
	FileListParamsPurposeTaskScreenshot            FileListParamsPurpose = "task_screenshot"
	FileListParamsPurposeTaskUiState               FileListParamsPurpose = "task_ui_state"
	FileListParamsPurposeTaskGif                   FileListParamsPurpose = "task_gif"
	FileListParamsPurposeSandboxScript             FileListParamsPurpose = "sandbox_script"
	FileListParamsPurposeSandboxRunOutput          FileListParamsPurpose = "sandbox_run_output"
	FileListParamsPurposeSandboxRunLog             FileListParamsPurpose = "sandbox_run_log"
	FileListParamsPurposeStreamFeedback            FileListParamsPurpose = "stream_feedback"
)

// Without status, deleted and deleting files are omitted.
type FileListParamsStatus string

const (
	FileListParamsStatusPending  FileListParamsStatus = "pending"
	FileListParamsStatusReady    FileListParamsStatus = "ready"
	FileListParamsStatusDeleting FileListParamsStatus = "deleting"
	FileListParamsStatusDeleted  FileListParamsStatus = "deleted"
)
