// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaccountnetworkpolicies


type DataDatabricksAccountNetworkPoliciesItemsIngressDryRunCrossWorkspaceAccessAllowRulesDestinationWorkspaceApi struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#excluded_scopes | DataDatabricksAccountNetworkPolicies#excluded_scopes}.
	ExcludedScopes *[]*string `field:"optional" json:"excludedScopes" yaml:"excludedScopes"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#scope_qualifier | DataDatabricksAccountNetworkPolicies#scope_qualifier}.
	ScopeQualifier *string `field:"optional" json:"scopeQualifier" yaml:"scopeQualifier"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#scopes | DataDatabricksAccountNetworkPolicies#scopes}.
	Scopes *[]*string `field:"optional" json:"scopes" yaml:"scopes"`
}

