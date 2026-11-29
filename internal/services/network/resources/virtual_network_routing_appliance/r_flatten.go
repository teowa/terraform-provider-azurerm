// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network_routing_appliance

import (
	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/location"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworkappliances"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

func (Resource) flatten(metadata sdk.ResourceMetaData, id *virtualnetworkappliances.VirtualNetworkApplianceId, model *virtualnetworkappliances.VirtualNetworkAppliance) error {
	state := VirtualNetworkRoutingApplianceModel{
		Name:              id.VirtualNetworkApplianceName,
		ResourceGroupName: id.ResourceGroupName,
	}

	if model != nil {
		state.Location = location.NormalizeNilable(model.Location)
		state.Tags = pointer.From(model.Tags)

		if props := model.Properties; props != nil {
			state.BandwidthInGbps = pointer.From(props.BandwidthInGbps)
			state.PrivateIPAddressVersion = pointer.FromEnum(props.PrivateIPAddressVersion)
			state.ResourceGuid = pointer.From(props.ResourceGuid)

			if props.Subnet != nil && props.Subnet.Id != nil {
				subnetId, err := commonids.ParseSubnetIDInsensitively(pointer.From(props.Subnet.Id))
				if err != nil {
					return err
				}

				state.SubnetId = subnetId.ID()
			}

			state.IPConfigurations = make([]IPConfigurationModel, 0)
			for _, config := range pointer.From(props.IPConfigurations) {
				ipConfiguration := IPConfigurationModel{
					Name: pointer.From(config.Name),
				}

				if configProps := config.Properties; configProps != nil {
					ipConfiguration.Primary = pointer.From(configProps.Primary)
					ipConfiguration.PrivateIPAddress = pointer.From(configProps.PrivateIPAddress)
					ipConfiguration.PrivateIPAddressAllocation = pointer.FromEnum(configProps.PrivateIPAllocationMethod)
				}

				state.IPConfigurations = append(state.IPConfigurations, ipConfiguration)
			}
		}
	}

	if err := pluginsdk.SetResourceIdentityData(metadata.ResourceData, id); err != nil {
		return err
	}

	return metadata.Encode(&state)
}
