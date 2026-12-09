// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
)

// MarketplaceService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewMarketplaceService] method instead.
type MarketplaceService struct {
	options       []option.RequestOption
	Functions     MarketplaceFunctionService
	Installations MarketplaceInstallationService
}

// NewMarketplaceService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewMarketplaceService(opts ...option.RequestOption) (r MarketplaceService) {
	r = MarketplaceService{}
	r.options = opts
	r.Functions = NewMarketplaceFunctionService(opts...)
	r.Installations = NewMarketplaceInstallationService(opts...)
	return
}
