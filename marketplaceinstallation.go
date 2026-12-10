// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// MarketplaceInstallationService contains methods and other services that help
// with interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMarketplaceInstallationService] method instead.
type MarketplaceInstallationService struct {
	options []option.RequestOption
}

// NewMarketplaceInstallationService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewMarketplaceInstallationService(opts ...option.RequestOption) (r MarketplaceInstallationService) {
	r = MarketplaceInstallationService{}
	r.options = opts
	return
}

// List your organisation’s marketplace installations
func (r *MarketplaceInstallationService) List(ctx context.Context, opts ...option.RequestOption) (res *MarketplaceInstallationListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "marketplace/installations"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type MarketplaceInstallationListResponse struct {
	Data MarketplaceInstallationListResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceInstallationListResponse) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceInstallationListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceInstallationListResponseData struct {
	Items []MarketplaceInstallationListResponseDataItem `json:"items" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceInstallationListResponseData) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceInstallationListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceInstallationListResponseDataItem struct {
	ID          string                                               `json:"id" api:"required" format:"uuid"`
	ConsentedAt time.Time                                            `json:"consentedAt" api:"required" format:"date-time"`
	ConsentedBy string                                               `json:"consentedBy" api:"required"`
	ListingID   string                                               `json:"listingId" api:"required" format:"uuid"`
	OrgID       string                                               `json:"orgId" api:"required"`
	Slug        string                                               `json:"slug" api:"required"`
	UpdatedAt   time.Time                                            `json:"updatedAt" api:"required" format:"date-time"`
	Versions    []MarketplaceInstallationListResponseDataItemVersion `json:"versions" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		ConsentedAt respjson.Field
		ConsentedBy respjson.Field
		ListingID   respjson.Field
		OrgID       respjson.Field
		Slug        respjson.Field
		UpdatedAt   respjson.Field
		Versions    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceInstallationListResponseDataItem) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceInstallationListResponseDataItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceInstallationListResponseDataItemVersion struct {
	ConsentedAt time.Time                                                  `json:"consentedAt" api:"required" format:"date-time"`
	ConsentedBy string                                                     `json:"consentedBy" api:"required"`
	Contract    MarketplaceInstallationListResponseDataItemVersionContract `json:"contract" api:"required"`
	ScriptID    string                                                     `json:"scriptId" api:"required" format:"uuid"`
	UpdatedAt   time.Time                                                  `json:"updatedAt" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ConsentedAt respjson.Field
		ConsentedBy respjson.Field
		Contract    respjson.Field
		ScriptID    respjson.Field
		UpdatedAt   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceInstallationListResponseDataItemVersion) RawJSON() string { return r.JSON.raw }
func (r *MarketplaceInstallationListResponseDataItemVersion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceInstallationListResponseDataItemVersionContract struct {
	Acknowledged    []MarketplaceInstallationListResponseDataItemVersionContractAcknowledged `json:"acknowledged" api:"required"`
	AcknowledgedFor string                                                                   `json:"acknowledgedFor" api:"required" format:"uuid"`
	DatasetKey      string                                                                   `json:"datasetKey" api:"required"`
	Hosts           []string                                                                 `json:"hosts" api:"required"`
	OutputKind      string                                                                   `json:"outputKind" api:"required"`
	Permissions     []MarketplaceInstallationListResponseDataItemVersionContractPermission   `json:"permissions" api:"required"`
	PublisherOrgID  string                                                                   `json:"publisherOrgId" api:"required"`
	// Any of "device", "mailbox", "proxy", "tasks", "ai".
	Requires []string `json:"requires" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Acknowledged    respjson.Field
		AcknowledgedFor respjson.Field
		DatasetKey      respjson.Field
		Hosts           respjson.Field
		OutputKind      respjson.Field
		Permissions     respjson.Field
		PublisherOrgID  respjson.Field
		Requires        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r MarketplaceInstallationListResponseDataItemVersionContract) RawJSON() string {
	return r.JSON.raw
}
func (r *MarketplaceInstallationListResponseDataItemVersionContract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceInstallationListResponseDataItemVersionContractAcknowledged struct {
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
func (r MarketplaceInstallationListResponseDataItemVersionContractAcknowledged) RawJSON() string {
	return r.JSON.raw
}
func (r *MarketplaceInstallationListResponseDataItemVersionContractAcknowledged) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type MarketplaceInstallationListResponseDataItemVersionContractPermission struct {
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
func (r MarketplaceInstallationListResponseDataItemVersionContractPermission) RawJSON() string {
	return r.JSON.raw
}
func (r *MarketplaceInstallationListResponseDataItemVersionContractPermission) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
