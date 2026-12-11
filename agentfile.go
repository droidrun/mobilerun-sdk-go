// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"encoding/json"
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

// AgentFileService contains methods and other services that help with interacting
// with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAgentFileService] method instead.
type AgentFileService struct {
	options []option.RequestOption
}

// NewAgentFileService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewAgentFileService(opts ...option.RequestOption) (r AgentFileService) {
	r = AgentFileService{}
	r.options = opts
	return
}

// Partial update of `displayName` and/or `enabled`. Only files with `zone=skills`
// are mutable; other zones return 422 `unsupported_zone`.
func (r *AgentFileService) Update(ctx context.Context, fileID string, body AgentFileUpdateParams, opts ...option.RequestOption) (res *AgentFileUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if fileID == "" {
		err = errors.New("missing required fileId parameter")
		return nil, err
	}
	path := fmt.Sprintf("agents/files/%s", fileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// List the ready files of one agent, optionally filtered by zone.
func (r *AgentFileService) List(ctx context.Context, agentID string, query AgentFileListParams, opts ...option.RequestOption) (res *AgentFileListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if agentID == "" {
		err = errors.New("missing required agentId parameter")
		return nil, err
	}
	path := fmt.Sprintf("agents/%s/files", agentID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Hard-delete a file.
func (r *AgentFileService) Delete(ctx context.Context, fileID string, opts ...option.RequestOption) (res *AgentFileDeleteResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if fileID == "" {
		err = errors.New("missing required fileId parameter")
		return nil, err
	}
	path := fmt.Sprintf("agents/files/%s", fileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Soft-cancels an in-flight upload before confirm, transitioning it to expired and
// deleting the underlying object. Only acts on `pending` uploads — refuses to
// touch `ready` files, so confirmed files are never removed. Idempotent:
// `{ cancelled: false }` if the file exists but is no longer pending.
func (r *AgentFileService) CancelPending(ctx context.Context, fileID string, opts ...option.RequestOption) (res *AgentFileCancelPendingResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if fileID == "" {
		err = errors.New("missing required fileId parameter")
		return nil, err
	}
	path := fmt.Sprintf("agents/files/%s/pending", fileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Confirm a file upload after validating the stored object with a server-side HEAD
// request.
func (r *AgentFileService) Confirm(ctx context.Context, fileID string, opts ...option.RequestOption) (res *AgentFileConfirmResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if fileID == "" {
		err = errors.New("missing required fileId parameter")
		return nil, err
	}
	path := fmt.Sprintf("agents/files/%s/confirm", fileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Redirects to a short-lived presigned download URL. Missing, non-ready, and files
// owned by another tenant all return the same 404 response.
func (r *AgentFileService) Download(ctx context.Context, fileID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if fileID == "" {
		err = errors.New("missing required fileId parameter")
		return err
	}
	path := fmt.Sprintf("agents/files/%s/download", fileID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, nil, opts...)
	return err
}

// List the user's ready files, optionally filtered by zone.
func (r *AgentFileService) ListAll(ctx context.Context, query AgentFileListAllParams, opts ...option.RequestOption) (res *AgentFileListAllResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "agents/files"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Mint a presigned PUT URL and a fileId for uploading a user file.
func (r *AgentFileService) UploadURL(ctx context.Context, body AgentFileUploadURLParams, opts ...option.RequestOption) (res *AgentFileUploadURLResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "agents/files/upload-url"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type AgentFileUpdateResponse struct {
	// Deprecated: use file.createdAt.
	//
	// Deprecated: deprecated
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Any of "user", "agent", "workflow".
	CreatedBy   AgentFileUpdateResponseCreatedBy `json:"createdBy" api:"required"`
	DisplayName string                           `json:"displayName" api:"required"`
	Enabled     bool                             `json:"enabled" api:"required"`
	File        AgentFileUpdateResponseFile      `json:"file" api:"required"`
	FileID      string                           `json:"fileId" api:"required" format:"uuid"`
	// Deprecated: use file.filename.
	//
	// Deprecated: deprecated
	Filename string `json:"filename" api:"required"`
	// Deprecated: use file.mimeType.
	//
	// Deprecated: deprecated
	MimeType string `json:"mimeType" api:"required"`
	// Deprecated: use file.sizeBytes.
	//
	// Deprecated: deprecated
	SizeBytes float64 `json:"sizeBytes" api:"required"`
	// True when the agent receives this file as an image (supported image type within
	// the size limit). Not a promise that it is attached to the next turn (per-turn
	// limit).
	VisionEligible bool `json:"visionEligible" api:"required"`
	// Any of "user", "agent", "workflow", "skills".
	Zone             AgentFileUpdateResponseZone                  `json:"zone" api:"required"`
	AgentID          string                                       `json:"agentId" format:"uuid"`
	CollectionStatus AgentFileUpdateResponseCollectionStatusUnion `json:"collectionStatus"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt        respjson.Field
		CreatedBy        respjson.Field
		DisplayName      respjson.Field
		Enabled          respjson.Field
		File             respjson.Field
		FileID           respjson.Field
		Filename         respjson.Field
		MimeType         respjson.Field
		SizeBytes        respjson.Field
		VisionEligible   respjson.Field
		Zone             respjson.Field
		AgentID          respjson.Field
		CollectionStatus respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUpdateResponseCreatedBy string

const (
	AgentFileUpdateResponseCreatedByUser     AgentFileUpdateResponseCreatedBy = "user"
	AgentFileUpdateResponseCreatedByAgent    AgentFileUpdateResponseCreatedBy = "agent"
	AgentFileUpdateResponseCreatedByWorkflow AgentFileUpdateResponseCreatedBy = "workflow"
)

type AgentFileUpdateResponseFile struct {
	ID         string                                `json:"id" api:"required" format:"uuid"`
	AttachedTo AgentFileUpdateResponseFileAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                                  `json:"billed" api:"required"`
	CreatedAt  time.Time                             `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                                `json:"createdBy" api:"required" format:"uuid"`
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
func (r AgentFileUpdateResponseFile) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUpdateResponseFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUpdateResponseFileAttachedTo struct {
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
func (r AgentFileUpdateResponseFileAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUpdateResponseFileAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUpdateResponseZone string

const (
	AgentFileUpdateResponseZoneUser     AgentFileUpdateResponseZone = "user"
	AgentFileUpdateResponseZoneAgent    AgentFileUpdateResponseZone = "agent"
	AgentFileUpdateResponseZoneWorkflow AgentFileUpdateResponseZone = "workflow"
	AgentFileUpdateResponseZoneSkills   AgentFileUpdateResponseZone = "skills"
)

// AgentFileUpdateResponseCollectionStatusUnion contains all possible properties
// and values from [AgentFileUpdateResponseCollectionStatusObject],
// [AgentFileUpdateResponseCollectionStatusObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AgentFileUpdateResponseCollectionStatusUnion struct {
	Completeness string `json:"completeness"`
	Coverage     string `json:"coverage"`
	EndReached   bool   `json:"endReached"`
	// This field is from variant [AgentFileUpdateResponseCollectionStatusObject].
	Records   AgentFileUpdateResponseCollectionStatusObjectRecords `json:"records"`
	Resumable bool                                                 `json:"resumable"`
	Version   float64                                              `json:"version"`
	JSON      struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Records      respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		raw          string
	} `json:"-"`
}

func (u AgentFileUpdateResponseCollectionStatusUnion) AsAgentFileUpdateResponseCollectionStatusObject() (v AgentFileUpdateResponseCollectionStatusObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AgentFileUpdateResponseCollectionStatusUnion) AsAgentFileUpdateResponseCollectionStatusObject2() (v AgentFileUpdateResponseCollectionStatusObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AgentFileUpdateResponseCollectionStatusUnion) RawJSON() string { return u.JSON.raw }

func (r *AgentFileUpdateResponseCollectionStatusUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUpdateResponseCollectionStatusObject struct {
	// Any of "complete", "partial", "none", "unknown".
	Completeness string `json:"completeness" api:"required"`
	// Any of "exhaustive", "bounded", "unknown".
	Coverage   string                                               `json:"coverage" api:"required"`
	EndReached bool                                                 `json:"endReached" api:"required"`
	Records    AgentFileUpdateResponseCollectionStatusObjectRecords `json:"records" api:"required"`
	Resumable  bool                                                 `json:"resumable" api:"required"`
	// Any of 1.
	Version float64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Records      respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileUpdateResponseCollectionStatusObject) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUpdateResponseCollectionStatusObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUpdateResponseCollectionStatusObjectRecords struct {
	Reported int64  `json:"reported" api:"required"`
	Unit     string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reported    respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileUpdateResponseCollectionStatusObjectRecords) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUpdateResponseCollectionStatusObjectRecords) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUpdateResponseCollectionStatusObject2 struct {
	// Any of "unknown".
	Completeness string `json:"completeness" api:"required"`
	// Any of "unknown".
	Coverage string `json:"coverage" api:"required"`
	// Any of false.
	EndReached bool `json:"endReached" api:"required"`
	// Any of false.
	Resumable bool `json:"resumable" api:"required"`
	// Any of 1.
	Version float64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileUpdateResponseCollectionStatusObject2) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUpdateResponseCollectionStatusObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListResponse struct {
	Files []AgentFileListResponseFile `json:"files" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Files       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListResponseFile struct {
	// Deprecated: use file.createdAt.
	//
	// Deprecated: deprecated
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Any of "user", "agent", "workflow".
	CreatedBy   string                        `json:"createdBy" api:"required"`
	DisplayName string                        `json:"displayName" api:"required"`
	Enabled     bool                          `json:"enabled" api:"required"`
	File        AgentFileListResponseFileFile `json:"file" api:"required"`
	FileID      string                        `json:"fileId" api:"required" format:"uuid"`
	// Deprecated: use file.filename.
	//
	// Deprecated: deprecated
	Filename string `json:"filename" api:"required"`
	// Deprecated: use file.mimeType.
	//
	// Deprecated: deprecated
	MimeType string `json:"mimeType" api:"required"`
	// Deprecated: use file.sizeBytes.
	//
	// Deprecated: deprecated
	SizeBytes float64 `json:"sizeBytes" api:"required"`
	// True when the agent receives this file as an image (supported image type within
	// the size limit). Not a promise that it is attached to the next turn (per-turn
	// limit).
	VisionEligible bool `json:"visionEligible" api:"required"`
	// Any of "user", "agent", "workflow", "skills".
	Zone             string                                         `json:"zone" api:"required"`
	AgentID          string                                         `json:"agentId" format:"uuid"`
	CollectionStatus AgentFileListResponseFileCollectionStatusUnion `json:"collectionStatus"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt        respjson.Field
		CreatedBy        respjson.Field
		DisplayName      respjson.Field
		Enabled          respjson.Field
		File             respjson.Field
		FileID           respjson.Field
		Filename         respjson.Field
		MimeType         respjson.Field
		SizeBytes        respjson.Field
		VisionEligible   respjson.Field
		Zone             respjson.Field
		AgentID          respjson.Field
		CollectionStatus respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListResponseFile) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListResponseFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListResponseFileFile struct {
	ID         string                                  `json:"id" api:"required" format:"uuid"`
	AttachedTo AgentFileListResponseFileFileAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                                    `json:"billed" api:"required"`
	CreatedAt  time.Time                               `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                                  `json:"createdBy" api:"required" format:"uuid"`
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
func (r AgentFileListResponseFileFile) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListResponseFileFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListResponseFileFileAttachedTo struct {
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
func (r AgentFileListResponseFileFileAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListResponseFileFileAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AgentFileListResponseFileCollectionStatusUnion contains all possible properties
// and values from [AgentFileListResponseFileCollectionStatusObject],
// [AgentFileListResponseFileCollectionStatusObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AgentFileListResponseFileCollectionStatusUnion struct {
	Completeness string `json:"completeness"`
	Coverage     string `json:"coverage"`
	EndReached   bool   `json:"endReached"`
	// This field is from variant [AgentFileListResponseFileCollectionStatusObject].
	Records   AgentFileListResponseFileCollectionStatusObjectRecords `json:"records"`
	Resumable bool                                                   `json:"resumable"`
	Version   float64                                                `json:"version"`
	JSON      struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Records      respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		raw          string
	} `json:"-"`
}

func (u AgentFileListResponseFileCollectionStatusUnion) AsAgentFileListResponseFileCollectionStatusObject() (v AgentFileListResponseFileCollectionStatusObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AgentFileListResponseFileCollectionStatusUnion) AsAgentFileListResponseFileCollectionStatusObject2() (v AgentFileListResponseFileCollectionStatusObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AgentFileListResponseFileCollectionStatusUnion) RawJSON() string { return u.JSON.raw }

func (r *AgentFileListResponseFileCollectionStatusUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListResponseFileCollectionStatusObject struct {
	// Any of "complete", "partial", "none", "unknown".
	Completeness string `json:"completeness" api:"required"`
	// Any of "exhaustive", "bounded", "unknown".
	Coverage   string                                                 `json:"coverage" api:"required"`
	EndReached bool                                                   `json:"endReached" api:"required"`
	Records    AgentFileListResponseFileCollectionStatusObjectRecords `json:"records" api:"required"`
	Resumable  bool                                                   `json:"resumable" api:"required"`
	// Any of 1.
	Version float64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Records      respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListResponseFileCollectionStatusObject) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListResponseFileCollectionStatusObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListResponseFileCollectionStatusObjectRecords struct {
	Reported int64  `json:"reported" api:"required"`
	Unit     string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reported    respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListResponseFileCollectionStatusObjectRecords) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListResponseFileCollectionStatusObjectRecords) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListResponseFileCollectionStatusObject2 struct {
	// Any of "unknown".
	Completeness string `json:"completeness" api:"required"`
	// Any of "unknown".
	Coverage string `json:"coverage" api:"required"`
	// Any of false.
	EndReached bool `json:"endReached" api:"required"`
	// Any of false.
	Resumable bool `json:"resumable" api:"required"`
	// Any of 1.
	Version float64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListResponseFileCollectionStatusObject2) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListResponseFileCollectionStatusObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileDeleteResponse struct {
	// Any of true.
	Ok bool `json:"ok" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Ok          respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentFileDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileCancelPendingResponse struct {
	Cancelled bool `json:"cancelled" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Cancelled   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileCancelPendingResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentFileCancelPendingResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileConfirmResponse struct {
	// Deprecated: use file.sizeBytes.
	//
	// Deprecated: deprecated
	ActualSizeBytes float64 `json:"actualSizeBytes" api:"required"`
	// Deprecated: use file.createdAt.
	//
	// Deprecated: deprecated
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Any of "user", "agent", "workflow".
	CreatedBy   AgentFileConfirmResponseCreatedBy `json:"createdBy" api:"required"`
	DisplayName string                            `json:"displayName" api:"required"`
	Enabled     bool                              `json:"enabled" api:"required"`
	File        AgentFileConfirmResponseFile      `json:"file" api:"required"`
	FileID      string                            `json:"fileId" api:"required" format:"uuid"`
	// Deprecated: use file.filename.
	//
	// Deprecated: deprecated
	Filename string `json:"filename" api:"required"`
	// Deprecated: use file.mimeType.
	//
	// Deprecated: deprecated
	MimeType string `json:"mimeType" api:"required"`
	// Deprecated: use file.sizeBytes.
	//
	// Deprecated: deprecated
	SizeBytes float64 `json:"sizeBytes" api:"required"`
	// Any of "ready".
	State AgentFileConfirmResponseState `json:"state" api:"required"`
	// True when the agent receives this file as an image (supported image type within
	// the size limit). Not a promise that it is attached to the next turn (per-turn
	// limit).
	VisionEligible bool `json:"visionEligible" api:"required"`
	// Any of "user", "agent", "workflow", "skills".
	Zone             AgentFileConfirmResponseZone                  `json:"zone" api:"required"`
	AgentID          string                                        `json:"agentId" format:"uuid"`
	CollectionStatus AgentFileConfirmResponseCollectionStatusUnion `json:"collectionStatus"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ActualSizeBytes  respjson.Field
		CreatedAt        respjson.Field
		CreatedBy        respjson.Field
		DisplayName      respjson.Field
		Enabled          respjson.Field
		File             respjson.Field
		FileID           respjson.Field
		Filename         respjson.Field
		MimeType         respjson.Field
		SizeBytes        respjson.Field
		State            respjson.Field
		VisionEligible   respjson.Field
		Zone             respjson.Field
		AgentID          respjson.Field
		CollectionStatus respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileConfirmResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentFileConfirmResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileConfirmResponseCreatedBy string

const (
	AgentFileConfirmResponseCreatedByUser     AgentFileConfirmResponseCreatedBy = "user"
	AgentFileConfirmResponseCreatedByAgent    AgentFileConfirmResponseCreatedBy = "agent"
	AgentFileConfirmResponseCreatedByWorkflow AgentFileConfirmResponseCreatedBy = "workflow"
)

type AgentFileConfirmResponseFile struct {
	ID         string                                 `json:"id" api:"required" format:"uuid"`
	AttachedTo AgentFileConfirmResponseFileAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                                   `json:"billed" api:"required"`
	CreatedAt  time.Time                              `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                                 `json:"createdBy" api:"required" format:"uuid"`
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
func (r AgentFileConfirmResponseFile) RawJSON() string { return r.JSON.raw }
func (r *AgentFileConfirmResponseFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileConfirmResponseFileAttachedTo struct {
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
func (r AgentFileConfirmResponseFileAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *AgentFileConfirmResponseFileAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileConfirmResponseState string

const (
	AgentFileConfirmResponseStateReady AgentFileConfirmResponseState = "ready"
)

type AgentFileConfirmResponseZone string

const (
	AgentFileConfirmResponseZoneUser     AgentFileConfirmResponseZone = "user"
	AgentFileConfirmResponseZoneAgent    AgentFileConfirmResponseZone = "agent"
	AgentFileConfirmResponseZoneWorkflow AgentFileConfirmResponseZone = "workflow"
	AgentFileConfirmResponseZoneSkills   AgentFileConfirmResponseZone = "skills"
)

// AgentFileConfirmResponseCollectionStatusUnion contains all possible properties
// and values from [AgentFileConfirmResponseCollectionStatusObject],
// [AgentFileConfirmResponseCollectionStatusObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AgentFileConfirmResponseCollectionStatusUnion struct {
	Completeness string `json:"completeness"`
	Coverage     string `json:"coverage"`
	EndReached   bool   `json:"endReached"`
	// This field is from variant [AgentFileConfirmResponseCollectionStatusObject].
	Records   AgentFileConfirmResponseCollectionStatusObjectRecords `json:"records"`
	Resumable bool                                                  `json:"resumable"`
	Version   float64                                               `json:"version"`
	JSON      struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Records      respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		raw          string
	} `json:"-"`
}

func (u AgentFileConfirmResponseCollectionStatusUnion) AsAgentFileConfirmResponseCollectionStatusObject() (v AgentFileConfirmResponseCollectionStatusObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AgentFileConfirmResponseCollectionStatusUnion) AsAgentFileConfirmResponseCollectionStatusObject2() (v AgentFileConfirmResponseCollectionStatusObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AgentFileConfirmResponseCollectionStatusUnion) RawJSON() string { return u.JSON.raw }

func (r *AgentFileConfirmResponseCollectionStatusUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileConfirmResponseCollectionStatusObject struct {
	// Any of "complete", "partial", "none", "unknown".
	Completeness string `json:"completeness" api:"required"`
	// Any of "exhaustive", "bounded", "unknown".
	Coverage   string                                                `json:"coverage" api:"required"`
	EndReached bool                                                  `json:"endReached" api:"required"`
	Records    AgentFileConfirmResponseCollectionStatusObjectRecords `json:"records" api:"required"`
	Resumable  bool                                                  `json:"resumable" api:"required"`
	// Any of 1.
	Version float64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Records      respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileConfirmResponseCollectionStatusObject) RawJSON() string { return r.JSON.raw }
func (r *AgentFileConfirmResponseCollectionStatusObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileConfirmResponseCollectionStatusObjectRecords struct {
	Reported int64  `json:"reported" api:"required"`
	Unit     string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reported    respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileConfirmResponseCollectionStatusObjectRecords) RawJSON() string { return r.JSON.raw }
func (r *AgentFileConfirmResponseCollectionStatusObjectRecords) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileConfirmResponseCollectionStatusObject2 struct {
	// Any of "unknown".
	Completeness string `json:"completeness" api:"required"`
	// Any of "unknown".
	Coverage string `json:"coverage" api:"required"`
	// Any of false.
	EndReached bool `json:"endReached" api:"required"`
	// Any of false.
	Resumable bool `json:"resumable" api:"required"`
	// Any of 1.
	Version float64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileConfirmResponseCollectionStatusObject2) RawJSON() string { return r.JSON.raw }
func (r *AgentFileConfirmResponseCollectionStatusObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListAllResponse struct {
	Files []AgentFileListAllResponseFile `json:"files" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Files       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListAllResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListAllResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListAllResponseFile struct {
	// Deprecated: use file.createdAt.
	//
	// Deprecated: deprecated
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Any of "user", "agent", "workflow".
	CreatedBy   string                           `json:"createdBy" api:"required"`
	DisplayName string                           `json:"displayName" api:"required"`
	Enabled     bool                             `json:"enabled" api:"required"`
	File        AgentFileListAllResponseFileFile `json:"file" api:"required"`
	FileID      string                           `json:"fileId" api:"required" format:"uuid"`
	// Deprecated: use file.filename.
	//
	// Deprecated: deprecated
	Filename string `json:"filename" api:"required"`
	// Deprecated: use file.mimeType.
	//
	// Deprecated: deprecated
	MimeType string `json:"mimeType" api:"required"`
	// Deprecated: use file.sizeBytes.
	//
	// Deprecated: deprecated
	SizeBytes float64 `json:"sizeBytes" api:"required"`
	// True when the agent receives this file as an image (supported image type within
	// the size limit). Not a promise that it is attached to the next turn (per-turn
	// limit).
	VisionEligible bool `json:"visionEligible" api:"required"`
	// Any of "user", "agent", "workflow", "skills".
	Zone             string                                            `json:"zone" api:"required"`
	AgentID          string                                            `json:"agentId" format:"uuid"`
	CollectionStatus AgentFileListAllResponseFileCollectionStatusUnion `json:"collectionStatus"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CreatedAt        respjson.Field
		CreatedBy        respjson.Field
		DisplayName      respjson.Field
		Enabled          respjson.Field
		File             respjson.Field
		FileID           respjson.Field
		Filename         respjson.Field
		MimeType         respjson.Field
		SizeBytes        respjson.Field
		VisionEligible   respjson.Field
		Zone             respjson.Field
		AgentID          respjson.Field
		CollectionStatus respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListAllResponseFile) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListAllResponseFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListAllResponseFileFile struct {
	ID         string                                     `json:"id" api:"required" format:"uuid"`
	AttachedTo AgentFileListAllResponseFileFileAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                                       `json:"billed" api:"required"`
	CreatedAt  time.Time                                  `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                                     `json:"createdBy" api:"required" format:"uuid"`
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
func (r AgentFileListAllResponseFileFile) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListAllResponseFileFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListAllResponseFileFileAttachedTo struct {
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
func (r AgentFileListAllResponseFileFileAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListAllResponseFileFileAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// AgentFileListAllResponseFileCollectionStatusUnion contains all possible
// properties and values from [AgentFileListAllResponseFileCollectionStatusObject],
// [AgentFileListAllResponseFileCollectionStatusObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type AgentFileListAllResponseFileCollectionStatusUnion struct {
	Completeness string `json:"completeness"`
	Coverage     string `json:"coverage"`
	EndReached   bool   `json:"endReached"`
	// This field is from variant [AgentFileListAllResponseFileCollectionStatusObject].
	Records   AgentFileListAllResponseFileCollectionStatusObjectRecords `json:"records"`
	Resumable bool                                                      `json:"resumable"`
	Version   float64                                                   `json:"version"`
	JSON      struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Records      respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		raw          string
	} `json:"-"`
}

func (u AgentFileListAllResponseFileCollectionStatusUnion) AsAgentFileListAllResponseFileCollectionStatusObject() (v AgentFileListAllResponseFileCollectionStatusObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u AgentFileListAllResponseFileCollectionStatusUnion) AsAgentFileListAllResponseFileCollectionStatusObject2() (v AgentFileListAllResponseFileCollectionStatusObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u AgentFileListAllResponseFileCollectionStatusUnion) RawJSON() string { return u.JSON.raw }

func (r *AgentFileListAllResponseFileCollectionStatusUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListAllResponseFileCollectionStatusObject struct {
	// Any of "complete", "partial", "none", "unknown".
	Completeness string `json:"completeness" api:"required"`
	// Any of "exhaustive", "bounded", "unknown".
	Coverage   string                                                    `json:"coverage" api:"required"`
	EndReached bool                                                      `json:"endReached" api:"required"`
	Records    AgentFileListAllResponseFileCollectionStatusObjectRecords `json:"records" api:"required"`
	Resumable  bool                                                      `json:"resumable" api:"required"`
	// Any of 1.
	Version float64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Records      respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListAllResponseFileCollectionStatusObject) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListAllResponseFileCollectionStatusObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListAllResponseFileCollectionStatusObjectRecords struct {
	Reported int64  `json:"reported" api:"required"`
	Unit     string `json:"unit" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reported    respjson.Field
		Unit        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListAllResponseFileCollectionStatusObjectRecords) RawJSON() string {
	return r.JSON.raw
}
func (r *AgentFileListAllResponseFileCollectionStatusObjectRecords) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListAllResponseFileCollectionStatusObject2 struct {
	// Any of "unknown".
	Completeness string `json:"completeness" api:"required"`
	// Any of "unknown".
	Coverage string `json:"coverage" api:"required"`
	// Any of false.
	EndReached bool `json:"endReached" api:"required"`
	// Any of false.
	Resumable bool `json:"resumable" api:"required"`
	// Any of 1.
	Version float64 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Completeness respjson.Field
		Coverage     respjson.Field
		EndReached   respjson.Field
		Resumable    respjson.Field
		Version      respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileListAllResponseFileCollectionStatusObject2) RawJSON() string { return r.JSON.raw }
func (r *AgentFileListAllResponseFileCollectionStatusObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUploadURLResponse struct {
	// Deprecated: use upload.expiresAt.
	//
	// Deprecated: deprecated
	ExpiresAt time.Time `json:"expiresAt" api:"required" format:"date-time"`
	FileID    string    `json:"fileId" api:"required" format:"uuid"`
	// Deprecated: use upload.url.
	//
	// Deprecated: deprecated
	PutURL string                         `json:"putUrl" api:"required" format:"uri"`
	File   AgentFileUploadURLResponseFile `json:"file"`
	// Deprecated: use upload.headers.
	//
	// Deprecated: deprecated
	PutHeaders map[string]string                `json:"putHeaders"`
	Upload     AgentFileUploadURLResponseUpload `json:"upload"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExpiresAt   respjson.Field
		FileID      respjson.Field
		PutURL      respjson.Field
		File        respjson.Field
		PutHeaders  respjson.Field
		Upload      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileUploadURLResponse) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUploadURLResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUploadURLResponseFile struct {
	ID         string                                   `json:"id" api:"required" format:"uuid"`
	AttachedTo AgentFileUploadURLResponseFileAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                                     `json:"billed" api:"required"`
	CreatedAt  time.Time                                `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                                   `json:"createdBy" api:"required" format:"uuid"`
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
func (r AgentFileUploadURLResponseFile) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUploadURLResponseFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUploadURLResponseFileAttachedTo struct {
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
func (r AgentFileUploadURLResponseFileAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUploadURLResponseFileAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUploadURLResponseUpload struct {
	ExpiresAt time.Time         `json:"expiresAt" api:"required" format:"date-time"`
	Headers   map[string]string `json:"headers" api:"required"`
	// Any of "PUT".
	Method string `json:"method" api:"required"`
	URL    string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExpiresAt   respjson.Field
		Headers     respjson.Field
		Method      respjson.Field
		URL         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r AgentFileUploadURLResponseUpload) RawJSON() string { return r.JSON.raw }
func (r *AgentFileUploadURLResponseUpload) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUpdateParams struct {
	DisplayName param.Opt[string] `json:"displayName,omitzero"`
	Enabled     param.Opt[bool]   `json:"enabled,omitzero"`
	paramObj
}

func (r AgentFileUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentFileUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentFileUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileListParams struct {
	// Any of "user", "agent", "workflow", "skills".
	Zone AgentFileListParamsZone `query:"zone,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AgentFileListParams]'s query parameters as `url.Values`.
func (r AgentFileListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AgentFileListParamsZone string

const (
	AgentFileListParamsZoneUser     AgentFileListParamsZone = "user"
	AgentFileListParamsZoneAgent    AgentFileListParamsZone = "agent"
	AgentFileListParamsZoneWorkflow AgentFileListParamsZone = "workflow"
	AgentFileListParamsZoneSkills   AgentFileListParamsZone = "skills"
)

type AgentFileListAllParams struct {
	// Any of "user", "agent", "workflow", "skills".
	Zone AgentFileListAllParamsZone `query:"zone,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [AgentFileListAllParams]'s query parameters as `url.Values`.
func (r AgentFileListAllParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type AgentFileListAllParamsZone string

const (
	AgentFileListAllParamsZoneUser     AgentFileListAllParamsZone = "user"
	AgentFileListAllParamsZoneAgent    AgentFileListAllParamsZone = "agent"
	AgentFileListAllParamsZoneWorkflow AgentFileListAllParamsZone = "workflow"
	AgentFileListAllParamsZoneSkills   AgentFileListAllParamsZone = "skills"
)

type AgentFileUploadURLParams struct {
	Filename      string            `json:"filename" api:"required"`
	MimeType      string            `json:"mimeType" api:"required"`
	SizeBytes     int64             `json:"sizeBytes" api:"required"`
	ChatSessionID param.Opt[string] `json:"chatSessionId,omitzero" format:"uuid"`
	// Any of "user", "skills".
	Zone AgentFileUploadURLParamsZone `json:"zone,omitzero"`
	paramObj
}

func (r AgentFileUploadURLParams) MarshalJSON() (data []byte, err error) {
	type shadow AgentFileUploadURLParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *AgentFileUploadURLParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type AgentFileUploadURLParamsZone string

const (
	AgentFileUploadURLParamsZoneUser   AgentFileUploadURLParamsZone = "user"
	AgentFileUploadURLParamsZoneSkills AgentFileUploadURLParamsZone = "skills"
)
