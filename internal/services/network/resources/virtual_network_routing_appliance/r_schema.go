// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network_routing_appliance

import (
	"regexp"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonschema"
	"github.com/hashicorp/go-azure-sdk/resource-manager/network/2025-07-01/virtualnetworkappliances"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func (Resource) Arguments() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"name": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
			ValidateFunc: validation.StringMatch(
				regexp.MustCompile(`^[0-9a-zA-Z]([0-9a-zA-Z_.-]{0,62}[0-9a-zA-Z_])?$`),
				"`name` must be between 1 and 64 characters, start with a letter or number, end with a letter, number, or underscore, and contain only letters, numbers, underscores, periods, and hyphens",
			),
		},

		"resource_group_name": commonschema.ResourceGroupName(),

		"location": commonschema.Location(),

		"bandwidth_in_gbps": {
			Type:         pluginsdk.TypeFloat,
			Required:     true,
			ForceNew:     true,
			ValidateFunc: validation.FloatInSlice([]float64{10, 50, 100, 200}),
		},

		"subnet_id": {
			Type:     pluginsdk.TypeString,
			Required: true,
			ForceNew: true,
			ValidateFunc: validation.All(
				commonids.ValidateSubnetID,
				validation.StringMatch(regexp.MustCompile(`(?i)/subnets/VirtualNetworkApplianceSubnet$`), "`subnet_id` must reference a subnet named `VirtualNetworkApplianceSubnet`"),
			),
		},

		"private_ip_address_version": {
			Type:     pluginsdk.TypeString,
			Optional: true,
			ForceNew: true,
			Default:  string(virtualnetworkappliances.VirtualNetworkApplianceIPVersionTypeIPvFour),
			ValidateFunc: validation.StringInSlice(
				virtualnetworkappliances.PossibleValuesForVirtualNetworkApplianceIPVersionType(),
				false,
			),
		},

		"tags": commonschema.Tags(),
	}
}

func (Resource) Attributes() map[string]*pluginsdk.Schema {
	return map[string]*pluginsdk.Schema{
		"ip_configuration": {
			Type:     pluginsdk.TypeList,
			Computed: true,
			Elem: &pluginsdk.Resource{
				Schema: map[string]*pluginsdk.Schema{
					"name": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},

					"primary": {
						Type:     pluginsdk.TypeBool,
						Computed: true,
					},

					"private_ip_address": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},

					"private_ip_address_allocation": {
						Type:     pluginsdk.TypeString,
						Computed: true,
					},
				},
			},
		},

		"resource_guid": {
			Type:     pluginsdk.TypeString,
			Computed: true,
		},
	}
}
