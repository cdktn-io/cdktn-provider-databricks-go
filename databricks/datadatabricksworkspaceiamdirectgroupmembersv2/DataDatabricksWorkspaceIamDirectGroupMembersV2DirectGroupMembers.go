// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksworkspaceiamdirectgroupmembersv2


type DataDatabricksWorkspaceIamDirectGroupMembersV2DirectGroupMembers struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/workspace_iam_direct_group_members_v2#name | DataDatabricksWorkspaceIamDirectGroupMembersV2#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/workspace_iam_direct_group_members_v2#provider_config | DataDatabricksWorkspaceIamDirectGroupMembersV2#provider_config}.
	ProviderConfig *DataDatabricksWorkspaceIamDirectGroupMembersV2DirectGroupMembersProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
}

