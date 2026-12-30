// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaccountnetworkpolicy


type DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspaces struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policy#all_workspaces | DataDatabricksAccountNetworkPolicy#all_workspaces}.
	AllWorkspaces interface{} `field:"optional" json:"allWorkspaces" yaml:"allWorkspaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policy#attached_workspaces | DataDatabricksAccountNetworkPolicy#attached_workspaces}.
	AttachedWorkspaces interface{} `field:"optional" json:"attachedWorkspaces" yaml:"attachedWorkspaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_network_policy#selected_workspaces | DataDatabricksAccountNetworkPolicy#selected_workspaces}.
	SelectedWorkspaces *DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspaces `field:"optional" json:"selectedWorkspaces" yaml:"selectedWorkspaces"`
}

