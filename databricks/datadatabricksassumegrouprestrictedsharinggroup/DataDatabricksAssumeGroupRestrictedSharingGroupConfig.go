// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksassumegrouprestrictedsharinggroup

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksAssumeGroupRestrictedSharingGroupConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/assume_group_restricted_sharing_group#name | DataDatabricksAssumeGroupRestrictedSharingGroup#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/assume_group_restricted_sharing_group#provider_config | DataDatabricksAssumeGroupRestrictedSharingGroup#provider_config}.
	ProviderConfig *DataDatabricksAssumeGroupRestrictedSharingGroupProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
}

