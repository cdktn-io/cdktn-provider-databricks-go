// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaccountnetworkpolicy


type DataDatabricksAccountNetworkPolicyEgress struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policy#network_access | DataDatabricksAccountNetworkPolicy#network_access}.
	NetworkAccess *DataDatabricksAccountNetworkPolicyEgressNetworkAccess `field:"optional" json:"networkAccess" yaml:"networkAccess"`
}

