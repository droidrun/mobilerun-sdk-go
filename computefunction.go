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
	"github.com/droidrun/mobilerun-sdk-go/v6/shared"
)

// ComputeFunctionService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewComputeFunctionService] method instead.
type ComputeFunctionService struct {
	options     []option.RequestOption
	Validations ComputeFunctionValidationService
	Versions    ComputeFunctionVersionService
	Runs        ComputeFunctionRunService
}

// NewComputeFunctionService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewComputeFunctionService(opts ...option.RequestOption) (r ComputeFunctionService) {
	r = ComputeFunctionService{}
	r.options = opts
	r.Validations = NewComputeFunctionValidationService(opts...)
	r.Versions = NewComputeFunctionVersionService(opts...)
	r.Runs = NewComputeFunctionRunService(opts...)
	return
}

// Create a function with its first immutable version
func (r *ComputeFunctionService) New(ctx context.Context, body ComputeFunctionNewParams, opts ...option.RequestOption) (res *ComputeFunctionNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "compute/functions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get function metadata
func (r *ComputeFunctionService) Get(ctx context.Context, functionID string, opts ...option.RequestOption) (res *ComputeFunctionGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if functionID == "" {
		err = errors.New("missing required functionId parameter")
		return nil, err
	}
	path := fmt.Sprintf("compute/functions/%s", functionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Rename a function or update its description
func (r *ComputeFunctionService) Update(ctx context.Context, functionID string, body ComputeFunctionUpdateParams, opts ...option.RequestOption) (res *ComputeFunctionUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if functionID == "" {
		err = errors.New("missing required functionId parameter")
		return nil, err
	}
	path := fmt.Sprintf("compute/functions/%s", functionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// List functions owned by this organisation
func (r *ComputeFunctionService) List(ctx context.Context, query ComputeFunctionListParams, opts ...option.RequestOption) (res *ComputeFunctionListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "compute/functions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Delete a function
func (r *ComputeFunctionService) Delete(ctx context.Context, functionID string, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if functionID == "" {
		err = errors.New("missing required functionId parameter")
		return err
	}
	path := fmt.Sprintf("compute/functions/%s", functionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

// List the runtimes a function version can run on
func (r *ComputeFunctionService) Runtimes(ctx context.Context, opts ...option.RequestOption) (res *ComputeFunctionRuntimesResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "compute/functions/runtimes"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Read verified function source
func (r *ComputeFunctionService) Source(ctx context.Context, functionID string, query ComputeFunctionSourceParams, opts ...option.RequestOption) (res *ComputeFunctionSourceResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if functionID == "" {
		err = errors.New("missing required functionId parameter")
		return nil, err
	}
	path := fmt.Sprintf("compute/functions/%s/source", functionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

type FunctionManifest struct {
	Credentials []FunctionManifestCredential `json:"credentials"`
	Hosts       []string                     `json:"hosts"`
	Scopes      []string                     `json:"scopes"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Credentials respjson.Field
		Hosts       respjson.Field
		Scopes      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionManifest) RawJSON() string { return r.JSON.raw }
func (r *FunctionManifest) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// ToParam converts this FunctionManifest to a FunctionManifestParam.
//
// Warning: the fields of the param type will not be present. ToParam should only
// be used at the last possible moment before sending a request. Test for this with
// FunctionManifestParam.Overrides()
func (r FunctionManifest) ToParam() FunctionManifestParam {
	return param.Override[FunctionManifestParam](json.RawMessage(r.RawJSON()))
}

type FunctionManifestCredential struct {
	Name        string `json:"name" api:"required"`
	PackageName string `json:"packageName" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		PackageName respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionManifestCredential) RawJSON() string { return r.JSON.raw }
func (r *FunctionManifestCredential) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionManifestParam struct {
	Credentials []FunctionManifestCredentialParam `json:"credentials,omitzero"`
	Hosts       []string                          `json:"hosts,omitzero"`
	Scopes      []string                          `json:"scopes,omitzero"`
	paramObj
}

func (r FunctionManifestParam) MarshalJSON() (data []byte, err error) {
	type shadow FunctionManifestParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FunctionManifestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Name, PackageName are required.
type FunctionManifestCredentialParam struct {
	Name        string `json:"name" api:"required"`
	PackageName string `json:"packageName" api:"required"`
	paramObj
}

func (r FunctionManifestCredentialParam) MarshalJSON() (data []byte, err error) {
	type shadow FunctionManifestCredentialParam
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *FunctionManifestCredentialParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionSource struct {
	FunctionID string `json:"functionId" api:"required" format:"uuid"`
	Sha256     string `json:"sha256" api:"required"`
	SizeBytes  int64  `json:"sizeBytes" api:"required"`
	Source     string `json:"source" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FunctionID  respjson.Field
		Sha256      respjson.Field
		SizeBytes   respjson.Field
		Source      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionSource) RawJSON() string { return r.JSON.raw }
func (r *FunctionSource) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersion struct {
	APIKey FunctionVersionAPIKeyUnion `json:"apiKey" api:"required"`
	// SHA-256 of the RFC 8785 contract (apiKey, datasetKey, inputSchema, manifest,
	// outputKind, outputSchema, requires); null until the version is ready.
	ContractSha256 string    `json:"contractSha256" api:"required"`
	CreatedAt      time.Time `json:"createdAt" api:"required" format:"date-time"`
	// The stored source of this version, as files-api describes it; null when there is
	// none.
	File         FunctionVersionFile         `json:"file" api:"required"`
	FunctionID   string                      `json:"functionId" api:"required" format:"uuid"`
	InputSchema  map[string]any              `json:"inputSchema" api:"required"`
	InspectError FunctionVersionInspectError `json:"inspectError" api:"required"`
	Manifest     FunctionManifest            `json:"manifest" api:"required"`
	// SHA-256 of the manifest in A1 v2 canonical bytes (code-point key order, ASCII).
	ManifestSha256 string         `json:"manifestSha256" api:"required"`
	OutputKind     string         `json:"outputKind" api:"required"`
	OutputSchema   map[string]any `json:"outputSchema" api:"required"`
	// What the function declares it needs; null for a version inspected by an older
	// runtime.
	Requires FunctionVersionRequires `json:"requires" api:"required"`
	// The runtime this version is pinned to; null for a version created before
	// pinning.
	RuntimeVersion string `json:"runtimeVersion" api:"required"`
	Sha256         string `json:"sha256" api:"required"`
	// Deprecated: use file.sizeBytes.
	//
	// Deprecated: deprecated
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// Any of "pending_inspection", "ready", "rejected".
	Status  FunctionVersionStatus `json:"status" api:"required"`
	Version int64                 `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		APIKey         respjson.Field
		ContractSha256 respjson.Field
		CreatedAt      respjson.Field
		File           respjson.Field
		FunctionID     respjson.Field
		InputSchema    respjson.Field
		InspectError   respjson.Field
		Manifest       respjson.Field
		ManifestSha256 respjson.Field
		OutputKind     respjson.Field
		OutputSchema   respjson.Field
		Requires       respjson.Field
		RuntimeVersion respjson.Field
		Sha256         respjson.Field
		SizeBytes      respjson.Field
		Status         respjson.Field
		Version        respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersion) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FunctionVersionAPIKeyUnion contains all possible properties and values from
// [FunctionVersionAPIKeyPermissions], [FunctionVersionAPIKeyFull].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FunctionVersionAPIKeyUnion struct {
	// This field is from variant [FunctionVersionAPIKeyPermissions].
	Permissions map[string][]string `json:"permissions"`
	// This field is from variant [FunctionVersionAPIKeyFull].
	Full bool `json:"full"`
	JSON struct {
		Permissions respjson.Field
		Full        respjson.Field
		raw         string
	} `json:"-"`
}

func (u FunctionVersionAPIKeyUnion) AsFunctionVersionAPIKeyPermissions() (v FunctionVersionAPIKeyPermissions) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FunctionVersionAPIKeyUnion) AsFunctionVersionAPIKeyFull() (v FunctionVersionAPIKeyFull) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FunctionVersionAPIKeyUnion) RawJSON() string { return u.JSON.raw }

func (r *FunctionVersionAPIKeyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionAPIKeyPermissions struct {
	Permissions map[string][]string `json:"permissions" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Permissions respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionAPIKeyPermissions) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionAPIKeyPermissions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionAPIKeyFull struct {
	// Any of true.
	Full bool `json:"full" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Full        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionAPIKeyFull) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionAPIKeyFull) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The stored source of this version, as files-api describes it; null when there is
// none.
type FunctionVersionFile struct {
	ID         string                        `json:"id" api:"required" format:"uuid"`
	AttachedTo FunctionVersionFileAttachedTo `json:"attachedTo" api:"required"`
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
func (r FunctionVersionFile) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionFileAttachedTo struct {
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
func (r FunctionVersionFileAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionFileAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionInspectError struct {
	Code    string                             `json:"code" api:"required"`
	Message string                             `json:"message" api:"required"`
	Errors  []FunctionVersionInspectErrorError `json:"errors"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		Errors      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionInspectError) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionInspectError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionInspectErrorError struct {
	Code    string                                 `json:"code" api:"required"`
	Message string                                 `json:"message" api:"required"`
	Line    int64                                  `json:"line"`
	Repair  FunctionVersionInspectErrorErrorRepair `json:"repair"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		Line        respjson.Field
		Repair      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionInspectErrorError) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionInspectErrorError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionInspectErrorErrorRepair struct {
	Action string `json:"action" api:"required"`
	Hint   string `json:"hint" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Hint        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionInspectErrorErrorRepair) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionInspectErrorErrorRepair) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// What the function declares it needs; null for a version inspected by an older
// runtime.
type FunctionVersionRequires struct {
	// Package names of the vault credentials the function reads, sorted and unique.
	Credentials []string `json:"credentials" api:"required"`
	// The function needs a device; a run without one is refused.
	Device bool `json:"device" api:"required"`
	// The function uses a mailbox.
	Mailbox bool `json:"mailbox" api:"required"`
	// The function uses a proxy.
	Proxy bool `json:"proxy" api:"required"`
	// The function starts tasks.
	Tasks bool `json:"tasks" api:"required"`
	// The function calls the platform AI; usage is billed to the run organization.
	AI bool `json:"ai"`
	// Label of the mailbox the function binds with binding(label=...); absent when it
	// takes the owner's only mailbox or uses none.
	MailboxLabel string                             `json:"mailboxLabel"`
	Slots        []FunctionVersionRequiresSlotUnion `json:"slots"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Credentials  respjson.Field
		Device       respjson.Field
		Mailbox      respjson.Field
		Proxy        respjson.Field
		Tasks        respjson.Field
		AI           respjson.Field
		MailboxLabel respjson.Field
		Slots        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionRequires) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionRequires) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// FunctionVersionRequiresSlotUnion contains all possible properties and values
// from [FunctionVersionRequiresSlotObject], [FunctionVersionRequiresSlotObject2],
// [FunctionVersionRequiresSlotObject3], [FunctionVersionRequiresSlotObject4].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type FunctionVersionRequiresSlotUnion struct {
	Kind    string `json:"kind"`
	Many    bool   `json:"many"`
	Name    string `json:"name"`
	Package string `json:"package"`
	JSON    struct {
		Kind    respjson.Field
		Many    respjson.Field
		Name    respjson.Field
		Package respjson.Field
		raw     string
	} `json:"-"`
}

func (u FunctionVersionRequiresSlotUnion) AsFunctionVersionRequiresSlotObject() (v FunctionVersionRequiresSlotObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FunctionVersionRequiresSlotUnion) AsFunctionVersionRequiresSlotObject2() (v FunctionVersionRequiresSlotObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FunctionVersionRequiresSlotUnion) AsFunctionVersionRequiresSlotObject3() (v FunctionVersionRequiresSlotObject3) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u FunctionVersionRequiresSlotUnion) AsFunctionVersionRequiresSlotObject4() (v FunctionVersionRequiresSlotObject4) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u FunctionVersionRequiresSlotUnion) RawJSON() string { return u.JSON.raw }

func (r *FunctionVersionRequiresSlotUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionRequiresSlotObject struct {
	// Any of "mailbox".
	Kind string `json:"kind" api:"required"`
	Many bool   `json:"many" api:"required"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		Many        respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionRequiresSlotObject) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionRequiresSlotObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionRequiresSlotObject2 struct {
	// Any of "mailboxes".
	Kind string `json:"kind" api:"required"`
	// Any of false.
	Many bool   `json:"many" api:"required"`
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		Many        respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionRequiresSlotObject2) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionRequiresSlotObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionRequiresSlotObject3 struct {
	// Any of "credential".
	Kind    string `json:"kind" api:"required"`
	Many    bool   `json:"many" api:"required"`
	Name    string `json:"name" api:"required"`
	Package string `json:"package" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		Many        respjson.Field
		Name        respjson.Field
		Package     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionRequiresSlotObject3) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionRequiresSlotObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionRequiresSlotObject4 struct {
	// Any of "credentials".
	Kind string `json:"kind" api:"required"`
	// Any of false.
	Many    bool   `json:"many" api:"required"`
	Name    string `json:"name" api:"required"`
	Package string `json:"package" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Kind        respjson.Field
		Many        respjson.Field
		Name        respjson.Field
		Package     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r FunctionVersionRequiresSlotObject4) RawJSON() string { return r.JSON.raw }
func (r *FunctionVersionRequiresSlotObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type FunctionVersionStatus string

const (
	FunctionVersionStatusPendingInspection FunctionVersionStatus = "pending_inspection"
	FunctionVersionStatusReady             FunctionVersionStatus = "ready"
	FunctionVersionStatusRejected          FunctionVersionStatus = "rejected"
)

type ServerlessFunction struct {
	ID              string    `json:"id" api:"required" format:"uuid"`
	AgentReleasable bool      `json:"agentReleasable" api:"required"`
	CreatedAt       time.Time `json:"createdAt" api:"required" format:"date-time"`
	Description     string    `json:"description" api:"required"`
	// The version that `version: 'latest'` runs now; null when no version can run.
	EffectiveVersion   int64           `json:"effectiveVersion" api:"required"`
	LatestReadyVersion int64           `json:"latestReadyVersion" api:"required"`
	LatestVersion      FunctionVersion `json:"latestVersion" api:"required"`
	// Any of "owner", "agent".
	ManagedBy       ServerlessFunctionManagedBy `json:"managedBy" api:"required"`
	Name            string                      `json:"name" api:"required"`
	ReleasedVersion int64                       `json:"releasedVersion" api:"required"`
	// Any of "automatic", "manual".
	ReleaseMode     ServerlessFunctionReleaseMode `json:"releaseMode" api:"required"`
	ReleaseRevision int64                         `json:"releaseRevision" api:"required"`
	UpdatedAt       time.Time                     `json:"updatedAt" api:"required" format:"date-time"`
	VersionCount    int64                         `json:"versionCount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                 respjson.Field
		AgentReleasable    respjson.Field
		CreatedAt          respjson.Field
		Description        respjson.Field
		EffectiveVersion   respjson.Field
		LatestReadyVersion respjson.Field
		LatestVersion      respjson.Field
		ManagedBy          respjson.Field
		Name               respjson.Field
		ReleasedVersion    respjson.Field
		ReleaseMode        respjson.Field
		ReleaseRevision    respjson.Field
		UpdatedAt          respjson.Field
		VersionCount       respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ServerlessFunction) RawJSON() string { return r.JSON.raw }
func (r *ServerlessFunction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ServerlessFunctionManagedBy string

const (
	ServerlessFunctionManagedByOwner ServerlessFunctionManagedBy = "owner"
	ServerlessFunctionManagedByAgent ServerlessFunctionManagedBy = "agent"
)

type ServerlessFunctionReleaseMode string

const (
	ServerlessFunctionReleaseModeAutomatic ServerlessFunctionReleaseMode = "automatic"
	ServerlessFunctionReleaseModeManual    ServerlessFunctionReleaseMode = "manual"
)

type ComputeFunctionNewResponse struct {
	Data ServerlessFunction `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionNewResponse) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionGetResponse struct {
	Data ServerlessFunction `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionGetResponse) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionUpdateResponse struct {
	Data ServerlessFunction `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionListResponse struct {
	Data ComputeFunctionListResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionListResponse) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionListResponseData struct {
	Items      []ServerlessFunction `json:"items" api:"required"`
	Pagination shared.Pagination    `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionListResponseData) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionRuntimesResponse struct {
	Data ComputeFunctionRuntimesResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionRuntimesResponse) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionRuntimesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionRuntimesResponseData struct {
	Items []ComputeFunctionRuntimesResponseDataItem `json:"items" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionRuntimesResponseData) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionRuntimesResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionRuntimesResponseDataItem struct {
	// Value of `runtimeVersion` when creating a function, version or validation.
	ID string `json:"id" api:"required"`
	// Whether new versions get this runtime when `runtimeVersion` is omitted.
	Default bool `json:"default" api:"required"`
	// Versions of the Mobilerun packages installed in the runtime.
	Packages ComputeFunctionRuntimesResponseDataItemPackages `json:"packages" api:"required"`
	Python   string                                          `json:"python" api:"required"`
	// A deprecated runtime keeps running its versions but cannot be chosen for a new
	// one.
	//
	// Any of "supported", "deprecated".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Default     respjson.Field
		Packages    respjson.Field
		Python      respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionRuntimesResponseDataItem) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionRuntimesResponseDataItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Versions of the Mobilerun packages installed in the runtime.
type ComputeFunctionRuntimesResponseDataItemPackages struct {
	MobilerunCore      string `json:"mobilerun-core" api:"required"`
	MobilerunFunctions string `json:"mobilerun-functions" api:"required"`
	MobilerunSDK       string `json:"mobilerun-sdk" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		MobilerunCore      respjson.Field
		MobilerunFunctions respjson.Field
		MobilerunSDK       respjson.Field
		ExtraFields        map[string]respjson.Field
		raw                string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionRuntimesResponseDataItemPackages) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionRuntimesResponseDataItemPackages) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionSourceResponse struct {
	Data FunctionSource `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ComputeFunctionSourceResponse) RawJSON() string { return r.JSON.raw }
func (r *ComputeFunctionSourceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionNewParams struct {
	Name        string            `json:"name" api:"required"`
	Source      string            `json:"source" api:"required"`
	Description param.Opt[string] `json:"description,omitzero"`
	// Runtime to pin the new version to; see GET /compute/functions/runtimes. Omit it
	// to use the default runtime.
	RuntimeVersion param.Opt[string]                   `json:"runtimeVersion,omitzero"`
	APIKey         ComputeFunctionNewParamsAPIKeyUnion `json:"apiKey,omitzero"`
	Manifest       FunctionManifestParam               `json:"manifest,omitzero"`
	paramObj
}

func (r ComputeFunctionNewParams) MarshalJSON() (data []byte, err error) {
	type shadow ComputeFunctionNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ComputeFunctionNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type ComputeFunctionNewParamsAPIKeyUnion struct {
	OfComputeFunctionNewsAPIKeyPermissions *ComputeFunctionNewParamsAPIKeyPermissions `json:",omitzero,inline"`
	OfComputeFunctionNewsAPIKeyFull        *ComputeFunctionNewParamsAPIKeyFull        `json:",omitzero,inline"`
	paramUnion
}

func (u ComputeFunctionNewParamsAPIKeyUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfComputeFunctionNewsAPIKeyPermissions, u.OfComputeFunctionNewsAPIKeyFull)
}
func (u *ComputeFunctionNewParamsAPIKeyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The property Permissions is required.
type ComputeFunctionNewParamsAPIKeyPermissions struct {
	Permissions map[string][]string `json:"permissions,omitzero" api:"required"`
	paramObj
}

func (r ComputeFunctionNewParamsAPIKeyPermissions) MarshalJSON() (data []byte, err error) {
	type shadow ComputeFunctionNewParamsAPIKeyPermissions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ComputeFunctionNewParamsAPIKeyPermissions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Full is required.
type ComputeFunctionNewParamsAPIKeyFull struct {
	// Any of true.
	Full bool `json:"full,omitzero" api:"required"`
	paramObj
}

func (r ComputeFunctionNewParamsAPIKeyFull) MarshalJSON() (data []byte, err error) {
	type shadow ComputeFunctionNewParamsAPIKeyFull
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ComputeFunctionNewParamsAPIKeyFull) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[ComputeFunctionNewParamsAPIKeyFull](
		"full", true,
	)
}

type ComputeFunctionUpdateParams struct {
	Description param.Opt[string] `json:"description,omitzero"`
	Name        param.Opt[string] `json:"name,omitzero"`
	paramObj
}

func (r ComputeFunctionUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow ComputeFunctionUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *ComputeFunctionUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ComputeFunctionListParams struct {
	Page     param.Opt[int64] `query:"page,omitzero" json:"-"`
	PageSize param.Opt[int64] `query:"pageSize,omitzero" json:"-"`
	// Case-insensitive substring match against the function name.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ComputeFunctionListParams]'s query parameters as
// `url.Values`.
func (r ComputeFunctionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type ComputeFunctionSourceParams struct {
	Version param.Opt[int64] `query:"version,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [ComputeFunctionSourceParams]'s query parameters as
// `url.Values`.
func (r ComputeFunctionSourceParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}
