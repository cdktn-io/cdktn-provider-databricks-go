// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package accountnetworkpolicy


type AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspaces struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_network_policy#all_workspaces | AccountNetworkPolicy#all_workspaces}.
	AllWorkspaces interface{} `field:"optional" json:"allWorkspaces" yaml:"allWorkspaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_network_policy#attached_workspaces | AccountNetworkPolicy#attached_workspaces}.
	AttachedWorkspaces interface{} `field:"optional" json:"attachedWorkspaces" yaml:"attachedWorkspaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_network_policy#selected_workspaces | AccountNetworkPolicy#selected_workspaces}.
	SelectedWorkspaces *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspaces `field:"optional" json:"selectedWorkspaces" yaml:"selectedWorkspaces"`
}

