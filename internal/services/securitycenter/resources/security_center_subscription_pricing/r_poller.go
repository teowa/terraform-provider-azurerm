// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package security_center_subscription_pricing

import (
	"context"
	"net/http"
	"time"

	"github.com/hashicorp/go-azure-sdk/resource-manager/security/2023-01-01/pricings"
	"github.com/hashicorp/terraform-provider-azurerm/internal/custompollers"
)

func updateSecurityCenterSubscriptionPricing(ctx context.Context, client *pricings.PricingsClient, id pricings.PricingId, pricing pricings.Pricing) (pricings.UpdateOperationResponse, error) {
	var updateResponse pricings.UpdateOperationResponse
	// Azure can still return HTTP 409 after a previous pricing update has returned successfully.
	poller := custompollers.NewEventualConsistencyPoller(1, func(pollerCtx context.Context) (*http.Response, error) {
		var err error
		updateResponse, err = client.Update(pollerCtx, id, pricing)
		return updateResponse.HttpResponse, err
	}, &custompollers.EventualConsistencyPollerOptions{
		Interval:              30 * time.Second,
		RetryErrorStatusCodes: []int{http.StatusConflict},
	})

	if err := poller.PollUntilDone(ctx); err != nil {
		return pricings.UpdateOperationResponse{}, err
	}
	return updateResponse, nil
}
