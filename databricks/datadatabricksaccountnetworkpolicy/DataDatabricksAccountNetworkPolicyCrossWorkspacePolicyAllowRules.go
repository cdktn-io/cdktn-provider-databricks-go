// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaccountnetworkpolicy


type DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRules struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policy#authentication | DataDatabricksAccountNetworkPolicy#authentication}.
	Authentication *DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesAuthentication `field:"optional" json:"authentication" yaml:"authentication"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policy#destination_scope | DataDatabricksAccountNetworkPolicy#destination_scope}.
	DestinationScope *DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScope `field:"optional" json:"destinationScope" yaml:"destinationScope"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policy#destination_workspaces | DataDatabricksAccountNetworkPolicy#destination_workspaces}.
	DestinationWorkspaces *DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspaces `field:"optional" json:"destinationWorkspaces" yaml:"destinationWorkspaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policy#label | DataDatabricksAccountNetworkPolicy#label}.
	Label *string `field:"optional" json:"label" yaml:"label"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policy#source_workspaces | DataDatabricksAccountNetworkPolicy#source_workspaces}.
	SourceWorkspaces *DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesSourceWorkspaces `field:"optional" json:"sourceWorkspaces" yaml:"sourceWorkspaces"`
}

