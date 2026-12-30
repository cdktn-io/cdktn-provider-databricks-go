// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaccountnetworkpolicies


type DataDatabricksAccountNetworkPoliciesItemsCrossWorkspacePolicyAllowRules struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#authentication | DataDatabricksAccountNetworkPolicies#authentication}.
	Authentication *DataDatabricksAccountNetworkPoliciesItemsCrossWorkspacePolicyAllowRulesAuthentication `field:"optional" json:"authentication" yaml:"authentication"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#destination_scope | DataDatabricksAccountNetworkPolicies#destination_scope}.
	DestinationScope *DataDatabricksAccountNetworkPoliciesItemsCrossWorkspacePolicyAllowRulesDestinationScope `field:"optional" json:"destinationScope" yaml:"destinationScope"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#destination_workspaces | DataDatabricksAccountNetworkPolicies#destination_workspaces}.
	DestinationWorkspaces *DataDatabricksAccountNetworkPoliciesItemsCrossWorkspacePolicyAllowRulesDestinationWorkspaces `field:"optional" json:"destinationWorkspaces" yaml:"destinationWorkspaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#label | DataDatabricksAccountNetworkPolicies#label}.
	Label *string `field:"optional" json:"label" yaml:"label"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#source_workspaces | DataDatabricksAccountNetworkPolicies#source_workspaces}.
	SourceWorkspaces *DataDatabricksAccountNetworkPoliciesItemsCrossWorkspacePolicyAllowRulesSourceWorkspaces `field:"optional" json:"sourceWorkspaces" yaml:"sourceWorkspaces"`
}

