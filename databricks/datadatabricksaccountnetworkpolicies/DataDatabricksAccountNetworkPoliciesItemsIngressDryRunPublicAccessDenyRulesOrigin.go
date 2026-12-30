// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaccountnetworkpolicies


type DataDatabricksAccountNetworkPoliciesItemsIngressDryRunPublicAccessDenyRulesOrigin struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#all_ip_ranges | DataDatabricksAccountNetworkPolicies#all_ip_ranges}.
	AllIpRanges interface{} `field:"optional" json:"allIpRanges" yaml:"allIpRanges"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#excluded_ip_ranges | DataDatabricksAccountNetworkPolicies#excluded_ip_ranges}.
	ExcludedIpRanges *DataDatabricksAccountNetworkPoliciesItemsIngressDryRunPublicAccessDenyRulesOriginExcludedIpRanges `field:"optional" json:"excludedIpRanges" yaml:"excludedIpRanges"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#included_ip_ranges | DataDatabricksAccountNetworkPolicies#included_ip_ranges}.
	IncludedIpRanges *DataDatabricksAccountNetworkPoliciesItemsIngressDryRunPublicAccessDenyRulesOriginIncludedIpRanges `field:"optional" json:"includedIpRanges" yaml:"includedIpRanges"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#managed_client_application | DataDatabricksAccountNetworkPolicies#managed_client_application}.
	ManagedClientApplication *DataDatabricksAccountNetworkPoliciesItemsIngressDryRunPublicAccessDenyRulesOriginManagedClientApplication `field:"optional" json:"managedClientApplication" yaml:"managedClientApplication"`
}

