// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network_routing_appliance

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/lang/response"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworkappliances"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (r Resource) Create() sdk.ResourceFunc {
	return sdk.ResourceFunc{
		Timeout: 30 * time.Minute,
		Func: func(ctx context.Context, metadata sdk.ResourceMetaData) error {
			client := metadata.Client.Network.VirtualNetworkAppliances

			var config VirtualNetworkRoutingApplianceModel
			if err := metadata.Decode(&config); err != nil {
				return fmt.Errorf("decoding: %+v", err)
			}

			id := virtualnetworkappliances.NewVirtualNetworkApplianceID(metadata.Client.Account.SubscriptionId, config.ResourceGroupName, config.Name)
			if !metadata.Client.Features.SkipImportCheckOnCreateAndAllowOverwritingExistingResources {
				existing, err := client.Get(ctx, id)
				if err != nil && !response.WasNotFound(existing.HttpResponse) {
					return fmt.Errorf("checking for presence of existing %s: %+v", id, err)
				}
				if !response.WasNotFound(existing.HttpResponse) {
					return metadata.ResourceRequiresImport(r.ResourceType(), id)
				}
			}

			payload := virtualnetworkappliances.VirtualNetworkAppliance{
				Location: pointer.To(location.Normalize(config.Location)),
				Properties: &virtualnetworkappliances.VirtualNetworkAppliancePropertiesFormat{
					BandwidthInGbps:         pointer.To(config.BandwidthInGbps),
					PrivateIPAddressVersion: pointer.ToEnum[virtualnetworkappliances.VirtualNetworkApplianceIPVersionType](config.PrivateIPAddressVersion),
					Subnet: &virtualnetworkappliances.Subnet{
						Id: pointer.To(config.SubnetId),
					},
				},
				Tags: pointer.To(config.Tags),
			}

			if err := client.CreateOrUpdateCallbackThenPoll(ctx, id, payload, metadata.SetIDAndIdentityCallback(&id)); err != nil {
				return fmt.Errorf("creating %s: %+v", id, err)
			}

			metadata.SetID(&id)

			return pluginsdk.SetResourceIdentityData(metadata.ResourceData, &id)
		},
	}
}
