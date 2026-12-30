// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaccountnetworkpolicies


type DataDatabricksAccountNetworkPoliciesItemsCrossWorkspacePolicyAllowRulesDestinationWorkspaces struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#all_workspaces | DataDatabricksAccountNetworkPolicies#all_workspaces}.
	AllWorkspaces interface{} `field:"optional" json:"allWorkspaces" yaml:"allWorkspaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#attached_workspaces | DataDatabricksAccountNetworkPolicies#attached_workspaces}.
	AttachedWorkspaces interface{} `field:"optional" json:"attachedWorkspaces" yaml:"attachedWorkspaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policies#selected_workspaces | DataDatabricksAccountNetworkPolicies#selected_workspaces}.
	SelectedWorkspaces *DataDatabricksAccountNetworkPoliciesItemsCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspaces `field:"optional" json:"selectedWorkspaces" yaml:"selectedWorkspaces"`
}

