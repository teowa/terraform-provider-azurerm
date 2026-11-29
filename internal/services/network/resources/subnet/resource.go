// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package subnet

import (
	"context"
	"errors"
	"time"

	"github.com/hashicorp/go-azure-helpers/resourcemanager/commonids"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-provider-azurerm/internal/features"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/pluginsdk"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

//go:generate go run ../../../../tools/generator-tests resourceidentity

func RegisterResource() *pluginsdk.Resource {
	r := &pluginsdk.Resource{
		Description: "Manages a subnet. Subnets represent network segments within the IP space defined by the Virtual Network.",
		Create:      resourceSubnetCreate,
		Read:        resourceSubnetRead,
		Update:      resourceSubnetUpdate,
		Delete:      resourceSubnetDelete,
		Importer:    pluginsdk.ImporterValidatingIdentity(&commonids.SubnetId{}),

		CustomizeDiff: pluginsdk.CustomDiffWithAll(
			pluginsdk.CustomizeDiffShim(func(ctx context.Context, diff *pluginsdk.ResourceDiff, v any) error {
				// Validate `sharing_scope` cannot be set when `default_outbound_access_enabled` is true.
				if diff.Get("sharing_scope").(string) != "" && diff.Get("default_outbound_access_enabled").(bool) {
					return errors.New("`sharing_scope` cannot be set if `default_outbound_access_enabled` is set to `true`")
				}
				return nil
			}),
		),

		Timeouts: &pluginsdk.ResourceTimeout{
			Create: pluginsdk.DefaultTimeout(30 * time.Minute),
			Read:   pluginsdk.DefaultTimeout(5 * time.Minute),
			Update: pluginsdk.DefaultTimeout(30 * time.Minute),
			Delete: pluginsdk.DefaultTimeout(30 * time.Minute),
		},

		Identity: &schema.ResourceIdentity{
			SchemaFunc: pluginsdk.GenerateIdentitySchema(&commonids.SubnetId{}),
		},

		Schema: subnetSchema(),
	}

	if !features.SixPointOh() {
		delegation := r.Schema["delegation"].Elem.(*pluginsdk.Resource)
		serviceDelegation := delegation.Schema["service_delegation"].Elem.(*pluginsdk.Resource)

		serviceDelegation.Schema["actions"] = &pluginsdk.Schema{
			Type:     pluginsdk.TypeSet,
			Optional: true,
			// Note: O+C because Azure ignores configured values and returns the actions fixed by the delegated service, so omitting this would otherwise cause a persistent diff
			Computed:   true,
			Deprecated: "`delegation.service_delegation.actions` will become read-only in v6.0 of the AzureRM Provider, since this property is read-only in the Azure API and any configured value is ignored",
			Elem: &pluginsdk.Schema{
				Type: pluginsdk.TypeString,
				ValidateFunc: validation.StringInSlice([]string{
					"Microsoft.Network/networkinterfaces/*",
					"Microsoft.Network/publicIPAddresses/join/action",
					"Microsoft.Network/publicIPAddresses/read",
					"Microsoft.Network/virtualNetworks/read",
					"Microsoft.Network/virtualNetworks/subnets/action",
					"Microsoft.Network/virtualNetworks/subnets/join/action",
					"Microsoft.Network/virtualNetworks/subnets/prepareNetworkPolicies/action",
					"Microsoft.Network/virtualNetworks/subnets/unprepareNetworkPolicies/action",
				}, false),
			},
		}
	}

	return r
}
