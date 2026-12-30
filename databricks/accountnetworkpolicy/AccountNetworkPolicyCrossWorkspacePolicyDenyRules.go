// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package accountnetworkpolicy


type AccountNetworkPolicyCrossWorkspacePolicyDenyRules struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_network_policy#authentication | AccountNetworkPolicy#authentication}.
	Authentication *AccountNetworkPolicyCrossWorkspacePolicyDenyRulesAuthentication `field:"optional" json:"authentication" yaml:"authentication"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_network_policy#destination_scope | AccountNetworkPolicy#destination_scope}.
	DestinationScope *AccountNetworkPolicyCrossWorkspacePolicyDenyRulesDestinationScope `field:"optional" json:"destinationScope" yaml:"destinationScope"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_network_policy#destination_workspaces | AccountNetworkPolicy#destination_workspaces}.
	DestinationWorkspaces *AccountNetworkPolicyCrossWorkspacePolicyDenyRulesDestinationWorkspaces `field:"optional" json:"destinationWorkspaces" yaml:"destinationWorkspaces"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_network_policy#label | AccountNetworkPolicy#label}.
	Label *string `field:"optional" json:"label" yaml:"label"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_network_policy#source_workspaces | AccountNetworkPolicy#source_workspaces}.
	SourceWorkspaces *AccountNetworkPolicyCrossWorkspacePolicyDenyRulesSourceWorkspaces `field:"optional" json:"sourceWorkspaces" yaml:"sourceWorkspaces"`
}

