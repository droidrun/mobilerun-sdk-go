// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apiquery"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// CommerceService contains methods and other services that help with interacting
// with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCommerceService] method instead.
type CommerceService struct {
	options []option.RequestOption
}

// NewCommerceService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCommerceService(opts ...option.RequestOption) (r CommerceService) {
	r = CommerceService{}
	r.options = opts
	return
}

// Get the balance, entitlements and usage of the organization
func (r *CommerceService) Balance(ctx context.Context, opts ...option.RequestOption) (res *CommerceBalanceResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "commerce/balance"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List the plans and add-ons that can be purchased
func (r *CommerceService) Catalog(ctx context.Context, query CommerceCatalogParams, opts ...option.RequestOption) (res *CommerceCatalogResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "commerce/catalog"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// List the cloud devices that can be purchased
func (r *CommerceService) Devices(ctx context.Context, opts ...option.RequestOption) (res *CommerceDevicesResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "commerce/devices"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type CommerceBalanceResponse struct {
	Entitlements []CommerceBalanceResponseEntitlement `json:"entitlements" api:"required"`
	Usage        CommerceBalanceResponseUsage         `json:"usage"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entitlements respjson.Field
		Usage        respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceBalanceResponse) RawJSON() string { return r.JSON.raw }
func (r *CommerceBalanceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceBalanceResponseEntitlement struct {
	Entitled    bool    `json:"entitled" api:"required"`
	Granted     float64 `json:"granted" api:"required"`
	Key         string  `json:"key" api:"required"`
	Label       string  `json:"label" api:"required"`
	NextResetAt float64 `json:"nextResetAt" api:"required"`
	Remaining   float64 `json:"remaining" api:"required"`
	Unlimited   bool    `json:"unlimited" api:"required"`
	Used        float64 `json:"used" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Entitled    respjson.Field
		Granted     respjson.Field
		Key         respjson.Field
		Label       respjson.Field
		NextResetAt respjson.Field
		Remaining   respjson.Field
		Unlimited   respjson.Field
		Used        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceBalanceResponseEntitlement) RawJSON() string { return r.JSON.raw }
func (r *CommerceBalanceResponseEntitlement) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceBalanceResponseUsage struct {
	Categories      []CommerceBalanceResponseUsageCategory      `json:"categories" api:"required"`
	CurrentPlan     CommerceBalanceResponseUsageCurrentPlan     `json:"currentPlan" api:"required"`
	Period          CommerceBalanceResponseUsagePeriod          `json:"period" api:"required"`
	RecommendedPlan CommerceBalanceResponseUsageRecommendedPlan `json:"recommendedPlan" api:"required"`
	Spending        CommerceBalanceResponseUsageSpending        `json:"spending" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Categories      respjson.Field
		CurrentPlan     respjson.Field
		Period          respjson.Field
		RecommendedPlan respjson.Field
		Spending        respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceBalanceResponseUsage) RawJSON() string { return r.JSON.raw }
func (r *CommerceBalanceResponseUsage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceBalanceResponseUsageCategory struct {
	Included     float64 `json:"included" api:"required"`
	IncludedUsed float64 `json:"includedUsed" api:"required"`
	// Any of "minutes", "credits", "traffic".
	Key            string  `json:"key" api:"required"`
	Label          string  `json:"label" api:"required"`
	OverageAllowed bool    `json:"overageAllowed" api:"required"`
	OverageCap     float64 `json:"overageCap" api:"required"`
	OverageUsed    float64 `json:"overageUsed" api:"required"`
	Remaining      float64 `json:"remaining" api:"required"`
	// Any of "included", "near_included_limit", "payg", "covered_by_credits",
	// "limit_reached", "unavailable".
	Status    string  `json:"status" api:"required"`
	Unit      string  `json:"unit" api:"required"`
	UnitPrice float64 `json:"unitPrice" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Included       respjson.Field
		IncludedUsed   respjson.Field
		Key            respjson.Field
		Label          respjson.Field
		OverageAllowed respjson.Field
		OverageCap     respjson.Field
		OverageUsed    respjson.Field
		Remaining      respjson.Field
		Status         respjson.Field
		Unit           respjson.Field
		UnitPrice      respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceBalanceResponseUsageCategory) RawJSON() string { return r.JSON.raw }
func (r *CommerceBalanceResponseUsageCategory) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceBalanceResponseUsageCurrentPlan struct {
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceBalanceResponseUsageCurrentPlan) RawJSON() string { return r.JSON.raw }
func (r *CommerceBalanceResponseUsageCurrentPlan) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceBalanceResponseUsagePeriod struct {
	End   float64 `json:"end" api:"required"`
	Start float64 `json:"start" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		End         respjson.Field
		Start       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceBalanceResponseUsagePeriod) RawJSON() string { return r.JSON.raw }
func (r *CommerceBalanceResponseUsagePeriod) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceBalanceResponseUsageRecommendedPlan struct {
	Name string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceBalanceResponseUsageRecommendedPlan) RawJSON() string { return r.JSON.raw }
func (r *CommerceBalanceResponseUsageRecommendedPlan) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceBalanceResponseUsageSpending struct {
	CapsUsd CommerceBalanceResponseUsageSpendingCapsUsd `json:"capsUsd" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CapsUsd     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceBalanceResponseUsageSpending) RawJSON() string { return r.JSON.raw }
func (r *CommerceBalanceResponseUsageSpending) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceBalanceResponseUsageSpendingCapsUsd struct {
	Credits float64 `json:"credits"`
	Minutes float64 `json:"minutes"`
	Traffic float64 `json:"traffic"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Credits     respjson.Field
		Minutes     respjson.Field
		Traffic     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceBalanceResponseUsageSpendingCapsUsd) RawJSON() string { return r.JSON.raw }
func (r *CommerceBalanceResponseUsageSpendingCapsUsd) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceCatalogResponse struct {
	Currency string                         `json:"currency" api:"required"`
	Offers   []CommerceCatalogResponseOffer `json:"offers" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Currency    respjson.Field
		Offers      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceCatalogResponse) RawJSON() string { return r.JSON.raw }
func (r *CommerceCatalogResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceCatalogResponseOffer struct {
	Availability CommerceCatalogResponseOfferAvailability `json:"availability" api:"required"`
	Category     string                                   `json:"category" api:"required"`
	Includes     []CommerceCatalogResponseOfferInclude    `json:"includes" api:"required"`
	// Any of "plan", "add_on".
	Kind      string                            `json:"kind" api:"required"`
	Name      string                            `json:"name" api:"required"`
	Price     CommerceCatalogResponseOfferPrice `json:"price" api:"required"`
	VariantOf string                            `json:"variantOf" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Availability respjson.Field
		Category     respjson.Field
		Includes     respjson.Field
		Kind         respjson.Field
		Name         respjson.Field
		Price        respjson.Field
		VariantOf    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceCatalogResponseOffer) RawJSON() string { return r.JSON.raw }
func (r *CommerceCatalogResponseOffer) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceCatalogResponseOfferAvailability struct {
	Countries []string `json:"countries" api:"required"`
	InStock   bool     `json:"inStock" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Countries   respjson.Field
		InStock     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceCatalogResponseOfferAvailability) RawJSON() string { return r.JSON.raw }
func (r *CommerceCatalogResponseOfferAvailability) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceCatalogResponseOfferInclude struct {
	Included  float64                                    `json:"included" api:"required"`
	Key       string                                     `json:"key" api:"required"`
	Label     string                                     `json:"label" api:"required"`
	Overage   CommerceCatalogResponseOfferIncludeOverage `json:"overage" api:"required"`
	Reset     CommerceCatalogResponseOfferIncludeReset   `json:"reset" api:"required"`
	Unlimited bool                                       `json:"unlimited" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Included    respjson.Field
		Key         respjson.Field
		Label       respjson.Field
		Overage     respjson.Field
		Reset       respjson.Field
		Unlimited   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceCatalogResponseOfferInclude) RawJSON() string { return r.JSON.raw }
func (r *CommerceCatalogResponseOfferInclude) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceCatalogResponseOfferIncludeOverage struct {
	Amount       float64 `json:"amount" api:"required"`
	BillingUnits float64 `json:"billingUnits" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount       respjson.Field
		BillingUnits respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceCatalogResponseOfferIncludeOverage) RawJSON() string { return r.JSON.raw }
func (r *CommerceCatalogResponseOfferIncludeOverage) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceCatalogResponseOfferIncludeReset struct {
	// Any of "minute", "hour", "day", "week", "month", "quarter", "semi_annual",
	// "year".
	Interval      string  `json:"interval" api:"required"`
	IntervalCount float64 `json:"intervalCount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Interval      respjson.Field
		IntervalCount respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceCatalogResponseOfferIncludeReset) RawJSON() string { return r.JSON.raw }
func (r *CommerceCatalogResponseOfferIncludeReset) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceCatalogResponseOfferPrice struct {
	Amount float64 `json:"amount" api:"required"`
	// Any of "one_off", "week", "month", "quarter", "semi_annual", "year".
	Interval      string  `json:"interval" api:"required"`
	IntervalCount float64 `json:"intervalCount" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount        respjson.Field
		Interval      respjson.Field
		IntervalCount respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceCatalogResponseOfferPrice) RawJSON() string { return r.JSON.raw }
func (r *CommerceCatalogResponseOfferPrice) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceDevicesResponse struct {
	Devices []CommerceDevicesResponseDevice `json:"devices" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Devices     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceDevicesResponse) RawJSON() string { return r.JSON.raw }
func (r *CommerceDevicesResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceDevicesResponseDevice struct {
	DeviceType  string                              `json:"deviceType" api:"required"`
	DisplayName string                              `json:"displayName" api:"required"`
	InStock     bool                                `json:"inStock" api:"required"`
	Prices      CommerceDevicesResponseDevicePrices `json:"prices" api:"required"`
	Purchasable bool                                `json:"purchasable" api:"required"`
	Regions     []string                            `json:"regions" api:"required"`
	SKU         string                              `json:"sku" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeviceType  respjson.Field
		DisplayName respjson.Field
		InStock     respjson.Field
		Prices      respjson.Field
		Purchasable respjson.Field
		Regions     respjson.Field
		SKU         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceDevicesResponseDevice) RawJSON() string { return r.JSON.raw }
func (r *CommerceDevicesResponseDevice) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceDevicesResponseDevicePrices struct {
	Monthly CommerceDevicesResponseDevicePricesMonthly `json:"monthly" api:"required"`
	Yearly  CommerceDevicesResponseDevicePricesYearly  `json:"yearly"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Monthly     respjson.Field
		Yearly      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceDevicesResponseDevicePrices) RawJSON() string { return r.JSON.raw }
func (r *CommerceDevicesResponseDevicePrices) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceDevicesResponseDevicePricesMonthly struct {
	Amount   float64 `json:"amount" api:"required"`
	Currency string  `json:"currency" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount      respjson.Field
		Currency    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceDevicesResponseDevicePricesMonthly) RawJSON() string { return r.JSON.raw }
func (r *CommerceDevicesResponseDevicePricesMonthly) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceDevicesResponseDevicePricesYearly struct {
	Amount            float64 `json:"amount" api:"required"`
	Currency          string  `json:"currency" api:"required"`
	MonthlyEquivalent float64 `json:"monthlyEquivalent" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Amount            respjson.Field
		Currency          respjson.Field
		MonthlyEquivalent respjson.Field
		ExtraFields       map[string]respjson.Field
		raw               string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CommerceDevicesResponseDevicePricesYearly) RawJSON() string { return r.JSON.raw }
func (r *CommerceDevicesResponseDevicePricesYearly) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CommerceCatalogParams struct {
	// Any of "plan", "device", "proxy", "number", "mailbox", "top_up".
	Category CommerceCatalogParamsCategory `query:"category,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [CommerceCatalogParams]'s query parameters as `url.Values`.
func (r CommerceCatalogParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type CommerceCatalogParamsCategory string

const (
	CommerceCatalogParamsCategoryPlan    CommerceCatalogParamsCategory = "plan"
	CommerceCatalogParamsCategoryDevice  CommerceCatalogParamsCategory = "device"
	CommerceCatalogParamsCategoryProxy   CommerceCatalogParamsCategory = "proxy"
	CommerceCatalogParamsCategoryNumber  CommerceCatalogParamsCategory = "number"
	CommerceCatalogParamsCategoryMailbox CommerceCatalogParamsCategory = "mailbox"
	CommerceCatalogParamsCategoryTopUp   CommerceCatalogParamsCategory = "top_up"
)
