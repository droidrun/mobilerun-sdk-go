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
	"github.com/droidrun/mobilerun-sdk-go/v6/shared"
)

// MarketplaceFunctionService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMarketplaceFunctionService] method instead.
type MarketplaceFunctionService struct {
	options []option.RequestOption
}

// NewMarketplaceFunctionService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewMarketplaceFunctionService(opts ...option.RequestOption) (r MarketplaceFunctionService) {
	r = MarketplaceFunctionService{}
	r.options = opts
	return
}

// Get an approved listing with its highest approved version
func (r *MarketplaceFunctionService) Get(ctx context.Context, slug string, opts ...option.RequestOption) (res *MarketplaceFunctionGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if slug == "" {
		err = errors.New("missing required slug parameter")
		return nil, err
	}
	path := fmt.Sprintf("marketplace/functions/%s", url.PathEscape(slug))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List approved marketplace functions
func (r *MarketplaceFunctionService) List(ctx context.Context, query MarketplaceFunctionListParams, opts ...option.RequestOption) (res *MarketplaceFunctionListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "marketplace/functions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// List approved versions, newest first
func (r *MarketplaceFunctionService) ListVersions(ctx context.Context, slug string, opts ...option.RequestOption) (res *MarketplaceFunctionListVersionsResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if slug == "" {
		err = errors.New("missing required slug parameter")
		return nil, err
	}
	path := fmt.Sprintf("marketplace/functions/%s/versions", url.PathEscape(slug))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type MarketplaceFunctionGetResponse struct {
	Data MarketplaceFunctionGetResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionGetResponse) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionGetResponseData struct {
	// Any of "public", "granted".
	Access      string `json:"access" api:"required"`
	Category    string `json:"category" api:"required"`
	Description string `json:"description" api:"required"`
	Icon        string `json:"icon" api:"required"`
	// The caller's organisation has an installation for this listing.
	Installed bool                                        `json:"installed" api:"required"`
	Publisher MarketplaceFunctionGetResponseDataPublisher `json:"publisher" api:"required"`
	Slug      string                                      `json:"slug" api:"required"`
	// Extra function minutes charged once per succeeded run; null = no fee.
	SuccessFeeMinutes float64                                   `json:"successFeeMinutes" api:"required"`
	Summary           string                                    `json:"summary" api:"required"`
	Title             string                                    `json:"title" api:"required"`
	Version           MarketplaceFunctionGetResponseDataVersion `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Access            respjson.Field
		Category          respjson.Field
		Description       respjson.Field
		Icon              respjson.Field
		Installed         respjson.Field
		Publisher         respjson.Field
		Slug              respjson.Field
		SuccessFeeMinutes respjson.Field
		Summary           respjson.Field
		Title             respjson.Field
		Version           respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionGetResponseData) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionGetResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionGetResponseDataPublisher struct {
	// Any of "official", "verified".
	Badge          string `json:"badge" api:"required"`
	Description    string `json:"description" api:"required"`
	Name           string `json:"name" api:"required"`
	SupportContact string `json:"supportContact" api:"required"`
	WebsiteURL     string `json:"websiteUrl" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Badge          respjson.Field
		Description    respjson.Field
		Name           respjson.Field
		SupportContact respjson.Field
		WebsiteURL     respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionGetResponseDataPublisher) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionGetResponseDataPublisher) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionGetResponseDataVersion struct {
	APIKeyPermissions map[string][]string `json:"apiKeyPermissions" api:"required"`
	ApprovedAt        time.Time           `json:"approvedAt" api:"required" format:"date-time"`
	// Whether the caller's organisation has consented to what this version asks for.
	Consent        MarketplaceFunctionGetResponseDataVersionConsent  `json:"consent" api:"required"`
	DatasetKey     string                                            `json:"datasetKey" api:"required"`
	FunctionID     string                                            `json:"functionId" api:"required" format:"uuid"`
	Hosts          []string                                          `json:"hosts" api:"required"`
	InputSchema    map[string]any                                    `json:"inputSchema" api:"required"`
	OutputKind     string                                            `json:"outputKind" api:"required"`
	OutputSchema   map[string]any                                    `json:"outputSchema" api:"required"`
	Requires       MarketplaceFunctionGetResponseDataVersionRequires `json:"requires" api:"required"`
	RequiresDevice bool                                              `json:"requiresDevice" api:"required"`
	Version        int64                                             `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		APIKeyPermissions respjson.Field
		ApprovedAt        respjson.Field
		Consent           respjson.Field
		DatasetKey        respjson.Field
		FunctionID        respjson.Field
		Hosts             respjson.Field
		InputSchema       respjson.Field
		OutputKind        respjson.Field
		OutputSchema      respjson.Field
		Requires          respjson.Field
		RequiresDevice    respjson.Field
		Version           respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionGetResponseDataVersion) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionGetResponseDataVersion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the caller's organisation has consented to what this version asks for.
type MarketplaceFunctionGetResponseDataVersionConsent struct {
	Covered bool                                                    `json:"covered" api:"required"`
	Missing MarketplaceFunctionGetResponseDataVersionConsentMissing `json:"missing" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Covered     respjson.Field
		Missing     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionGetResponseDataVersionConsent) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionGetResponseDataVersionConsent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionGetResponseDataVersionConsentMissing struct {
	ConsumerDataReads []MarketplaceFunctionGetResponseDataVersionConsentMissingConsumerDataRead `json:"consumerDataReads" api:"required"`
	DatasetKey        bool                                                                      `json:"datasetKey" api:"required"`
	Hosts             []string                                                                  `json:"hosts" api:"required"`
	OutputKind        bool                                                                      `json:"outputKind" api:"required"`
	Permissions       []MarketplaceFunctionGetResponseDataVersionConsentMissingPermission       `json:"permissions" api:"required"`
	PublisherOrgID    bool                                                                      `json:"publisherOrgId" api:"required"`
	// Any of "device", "mailbox", "proxy", "tasks", "ai".
	Requires []string `json:"requires" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConsumerDataReads respjson.Field
		DatasetKey        respjson.Field
		Hosts             respjson.Field
		OutputKind        respjson.Field
		Permissions       respjson.Field
		PublisherOrgID    respjson.Field
		Requires          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionGetResponseDataVersionConsentMissing) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionGetResponseDataVersionConsentMissing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionGetResponseDataVersionConsentMissingConsumerDataRead struct {
	// Any of "read".
	Action string `json:"action" api:"required"`
	// Any of "mailbox", "phone_number", "proxy", "device_profile".
	Resource string `json:"resource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Resource    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionGetResponseDataVersionConsentMissingConsumerDataRead) RawJSON() string {
	return r.JSON.raw
}
func (r *MarketplaceFunctionGetResponseDataVersionConsentMissingConsumerDataRead) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionGetResponseDataVersionConsentMissingPermission struct {
	Action   string `json:"action" api:"required"`
	Resource string `json:"resource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Resource    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionGetResponseDataVersionConsentMissingPermission) RawJSON() string {
	return r.JSON.raw
}
func (r *MarketplaceFunctionGetResponseDataVersionConsentMissingPermission) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionGetResponseDataVersionRequires struct {
	// Platform AI usage of a run is billed to the organisation that starts it.
	AI      bool `json:"ai" api:"required"`
	Device  bool `json:"device" api:"required"`
	Mailbox bool `json:"mailbox" api:"required"`
	Proxy   bool `json:"proxy" api:"required"`
	Tasks   bool `json:"tasks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AI          respjson.Field
		Device      respjson.Field
		Mailbox     respjson.Field
		Proxy       respjson.Field
		Tasks       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionGetResponseDataVersionRequires) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionGetResponseDataVersionRequires) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListResponse struct {
	Data MarketplaceFunctionListResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListResponse) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListResponseData struct {
	Items      []MarketplaceFunctionListResponseDataItem `json:"items" api:"required"`
	Pagination shared.Pagination                         `json:"pagination" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		Pagination  respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListResponseData) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListResponseDataItem struct {
	// Any of "public", "granted".
	Access      string `json:"access" api:"required"`
	Category    string `json:"category" api:"required"`
	Description string `json:"description" api:"required"`
	Icon        string `json:"icon" api:"required"`
	// The caller's organisation has an installation for this listing.
	Installed bool                                             `json:"installed" api:"required"`
	Publisher MarketplaceFunctionListResponseDataItemPublisher `json:"publisher" api:"required"`
	Slug      string                                           `json:"slug" api:"required"`
	// Extra function minutes charged once per succeeded run; null = no fee.
	SuccessFeeMinutes float64                                        `json:"successFeeMinutes" api:"required"`
	Summary           string                                         `json:"summary" api:"required"`
	Title             string                                         `json:"title" api:"required"`
	Version           MarketplaceFunctionListResponseDataItemVersion `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Access            respjson.Field
		Category          respjson.Field
		Description       respjson.Field
		Icon              respjson.Field
		Installed         respjson.Field
		Publisher         respjson.Field
		Slug              respjson.Field
		SuccessFeeMinutes respjson.Field
		Summary           respjson.Field
		Title             respjson.Field
		Version           respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListResponseDataItem) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListResponseDataItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListResponseDataItemPublisher struct {
	// Any of "official", "verified".
	Badge          string `json:"badge" api:"required"`
	Description    string `json:"description" api:"required"`
	Name           string `json:"name" api:"required"`
	SupportContact string `json:"supportContact" api:"required"`
	WebsiteURL     string `json:"websiteUrl" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Badge          respjson.Field
		Description    respjson.Field
		Name           respjson.Field
		SupportContact respjson.Field
		WebsiteURL     respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListResponseDataItemPublisher) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListResponseDataItemPublisher) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListResponseDataItemVersion struct {
	APIKeyPermissions map[string][]string                                    `json:"apiKeyPermissions" api:"required"`
	ApprovedAt        time.Time                                              `json:"approvedAt" api:"required" format:"date-time"`
	DatasetKey        string                                                 `json:"datasetKey" api:"required"`
	FunctionID        string                                                 `json:"functionId" api:"required" format:"uuid"`
	Hosts             []string                                               `json:"hosts" api:"required"`
	InputSchema       map[string]any                                         `json:"inputSchema" api:"required"`
	OutputKind        string                                                 `json:"outputKind" api:"required"`
	OutputSchema      map[string]any                                         `json:"outputSchema" api:"required"`
	Requires          MarketplaceFunctionListResponseDataItemVersionRequires `json:"requires" api:"required"`
	RequiresDevice    bool                                                   `json:"requiresDevice" api:"required"`
	Version           int64                                                  `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		APIKeyPermissions respjson.Field
		ApprovedAt        respjson.Field
		DatasetKey        respjson.Field
		FunctionID        respjson.Field
		Hosts             respjson.Field
		InputSchema       respjson.Field
		OutputKind        respjson.Field
		OutputSchema      respjson.Field
		Requires          respjson.Field
		RequiresDevice    respjson.Field
		Version           respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListResponseDataItemVersion) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListResponseDataItemVersion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListResponseDataItemVersionRequires struct {
	// Platform AI usage of a run is billed to the organisation that starts it.
	AI      bool `json:"ai" api:"required"`
	Device  bool `json:"device" api:"required"`
	Mailbox bool `json:"mailbox" api:"required"`
	Proxy   bool `json:"proxy" api:"required"`
	Tasks   bool `json:"tasks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AI          respjson.Field
		Device      respjson.Field
		Mailbox     respjson.Field
		Proxy       respjson.Field
		Tasks       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListResponseDataItemVersionRequires) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListResponseDataItemVersionRequires) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListVersionsResponse struct {
	Data MarketplaceFunctionListVersionsResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListVersionsResponse) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListVersionsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListVersionsResponseData struct {
	Items []MarketplaceFunctionListVersionsResponseDataItem `json:"items" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListVersionsResponseData) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListVersionsResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListVersionsResponseDataItem struct {
	APIKeyPermissions map[string][]string `json:"apiKeyPermissions" api:"required"`
	ApprovedAt        time.Time           `json:"approvedAt" api:"required" format:"date-time"`
	// Whether the caller's organisation has consented to what this version asks for.
	Consent        MarketplaceFunctionListVersionsResponseDataItemConsent  `json:"consent" api:"required"`
	DatasetKey     string                                                  `json:"datasetKey" api:"required"`
	FunctionID     string                                                  `json:"functionId" api:"required" format:"uuid"`
	Hosts          []string                                                `json:"hosts" api:"required"`
	InputSchema    map[string]any                                          `json:"inputSchema" api:"required"`
	OutputKind     string                                                  `json:"outputKind" api:"required"`
	OutputSchema   map[string]any                                          `json:"outputSchema" api:"required"`
	Requires       MarketplaceFunctionListVersionsResponseDataItemRequires `json:"requires" api:"required"`
	RequiresDevice bool                                                    `json:"requiresDevice" api:"required"`
	Version        int64                                                   `json:"version" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		APIKeyPermissions respjson.Field
		ApprovedAt        respjson.Field
		Consent           respjson.Field
		DatasetKey        respjson.Field
		FunctionID        respjson.Field
		Hosts             respjson.Field
		InputSchema       respjson.Field
		OutputKind        respjson.Field
		OutputSchema      respjson.Field
		Requires          respjson.Field
		RequiresDevice    respjson.Field
		Version           respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListVersionsResponseDataItem) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListVersionsResponseDataItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Whether the caller's organisation has consented to what this version asks for.
type MarketplaceFunctionListVersionsResponseDataItemConsent struct {
	Covered bool                                                          `json:"covered" api:"required"`
	Missing MarketplaceFunctionListVersionsResponseDataItemConsentMissing `json:"missing" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Covered     respjson.Field
		Missing     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListVersionsResponseDataItemConsent) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListVersionsResponseDataItemConsent) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListVersionsResponseDataItemConsentMissing struct {
	ConsumerDataReads []MarketplaceFunctionListVersionsResponseDataItemConsentMissingConsumerDataRead `json:"consumerDataReads" api:"required"`
	DatasetKey        bool                                                                            `json:"datasetKey" api:"required"`
	Hosts             []string                                                                        `json:"hosts" api:"required"`
	OutputKind        bool                                                                            `json:"outputKind" api:"required"`
	Permissions       []MarketplaceFunctionListVersionsResponseDataItemConsentMissingPermission       `json:"permissions" api:"required"`
	PublisherOrgID    bool                                                                            `json:"publisherOrgId" api:"required"`
	// Any of "device", "mailbox", "proxy", "tasks", "ai".
	Requires []string `json:"requires" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConsumerDataReads respjson.Field
		DatasetKey        respjson.Field
		Hosts             respjson.Field
		OutputKind        respjson.Field
		Permissions       respjson.Field
		PublisherOrgID    respjson.Field
		Requires          respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListVersionsResponseDataItemConsentMissing) RawJSON() string {
	return r.JSON.raw
}
func (r *MarketplaceFunctionListVersionsResponseDataItemConsentMissing) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListVersionsResponseDataItemConsentMissingConsumerDataRead struct {
	// Any of "read".
	Action string `json:"action" api:"required"`
	// Any of "mailbox", "phone_number", "proxy", "device_profile".
	Resource string `json:"resource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Resource    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListVersionsResponseDataItemConsentMissingConsumerDataRead) RawJSON() string {
	return r.JSON.raw
}
func (r *MarketplaceFunctionListVersionsResponseDataItemConsentMissingConsumerDataRead) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListVersionsResponseDataItemConsentMissingPermission struct {
	Action   string `json:"action" api:"required"`
	Resource string `json:"resource" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Resource    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListVersionsResponseDataItemConsentMissingPermission) RawJSON() string {
	return r.JSON.raw
}
func (r *MarketplaceFunctionListVersionsResponseDataItemConsentMissingPermission) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListVersionsResponseDataItemRequires struct {
	// Platform AI usage of a run is billed to the organisation that starts it.
	AI      bool `json:"ai" api:"required"`
	Device  bool `json:"device" api:"required"`
	Mailbox bool `json:"mailbox" api:"required"`
	Proxy   bool `json:"proxy" api:"required"`
	Tasks   bool `json:"tasks" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AI          respjson.Field
		Device      respjson.Field
		Mailbox     respjson.Field
		Proxy       respjson.Field
		Tasks       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceFunctionListVersionsResponseDataItemRequires) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceFunctionListVersionsResponseDataItemRequires) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceFunctionListParams struct {
	Category param.Opt[string] `query:"category,omitzero" json:"-"`
	// Return only the listing of this function.
	FunctionID param.Opt[string] `query:"functionId,omitzero" format:"uuid" json:"-"`
	Page       param.Opt[int64]  `query:"page,omitzero" json:"-"`
	PageSize   param.Opt[int64]  `query:"pageSize,omitzero" json:"-"`
	// Case-insensitive substring of title or summary.
	Search param.Opt[string] `query:"search,omitzero" json:"-"`
	// Only listings the caller's organisation has installed (true).
	//
	// Any of "true", "false".
	Installed MarketplaceFunctionListParamsInstalled `query:"installed,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [MarketplaceFunctionListParams]'s query parameters as
// `url.Values`.
func (r MarketplaceFunctionListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only listings the caller's organisation has installed (true).
type MarketplaceFunctionListParamsInstalled string

const (
	MarketplaceFunctionListParamsInstalledTrue  MarketplaceFunctionListParamsInstalled = "true"
	MarketplaceFunctionListParamsInstalledFalse MarketplaceFunctionListParamsInstalled = "false"
)
