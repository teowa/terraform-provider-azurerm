// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package virtual_network_routing_appliance

type VirtualNetworkRoutingApplianceModel struct {
	Name                    string                 `tfschema:"name"`
	ResourceGroupName       string                 `tfschema:"resource_group_name"`
	Location                string                 `tfschema:"location"`
	BandwidthInGbps         float64                `tfschema:"bandwidth_in_gbps"`
	SubnetId                string                 `tfschema:"subnet_id"`
	PrivateIPAddressVersion string                 `tfschema:"private_ip_address_version"`
	Tags                    map[string]string      `tfschema:"tags"`
	IPConfigurations        []IPConfigurationModel `tfschema:"ip_configuration"`
	ResourceGuid            string                 `tfschema:"resource_guid"`
}

type IPConfigurationModel struct {
	Name                       string `tfschema:"name"`
	Primary                    bool   `tfschema:"primary"`
	PrivateIPAddress           string `tfschema:"private_ip_address"`
	PrivateIPAddressAllocation string `tfschema:"private_ip_address_allocation"`
}

func (Resource) ModelObject() any {
	return &VirtualNetworkRoutingApplianceModel{}
}
