// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network_routing_appliance

import (
	"github.com/hashicorp/go-azure-helpers/resourcemanager/resourceids"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworkappliances"
	"github.com/hashicorp/terraform-provider-azurerm/internal/sdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity -test-sequential

type Resource struct{}

var (
	_ sdk.ResourceWithUpdate   = Resource{}
	_ sdk.ResourceWithIdentity = Resource{}
)

func (Resource) ResourceType() string {
	return "azurerm_virtual_network_routing_appliance"
}

func (Resource) IDValidationFunc() pluginsdk.SchemaValidateFunc {
	return virtualnetworkappliances.ValidateVirtualNetworkApplianceID
}

func (Resource) Identity() resourceids.ResourceId {
	return &virtualnetworkappliances.VirtualNetworkApplianceId{}
}
