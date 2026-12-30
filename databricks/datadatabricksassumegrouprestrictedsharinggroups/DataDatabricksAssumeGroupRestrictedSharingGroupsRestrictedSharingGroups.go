// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksassumegrouprestrictedsharinggroups


type DataDatabricksAssumeGroupRestrictedSharingGroupsRestrictedSharingGroups struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/assume_group_restricted_sharing_groups#name | DataDatabricksAssumeGroupRestrictedSharingGroups#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/assume_group_restricted_sharing_groups#provider_config | DataDatabricksAssumeGroupRestrictedSharingGroups#provider_config}.
	ProviderConfig *DataDatabricksAssumeGroupRestrictedSharingGroupsRestrictedSharingGroupsProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
}

