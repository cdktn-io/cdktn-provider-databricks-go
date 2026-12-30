// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package workspaceiamworkspaceidentitydetailv2

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type WorkspaceIamWorkspaceIdentityDetailV2Config struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/workspace_iam_workspace_identity_detail_v2#parent | WorkspaceIamWorkspaceIdentityDetailV2#parent}.
	Parent *string `field:"required" json:"parent" yaml:"parent"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/workspace_iam_workspace_identity_detail_v2#provider_config | WorkspaceIamWorkspaceIdentityDetailV2#provider_config}.
	ProviderConfig *WorkspaceIamWorkspaceIdentityDetailV2ProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/workspace_iam_workspace_identity_detail_v2#workspace_identity_status | WorkspaceIamWorkspaceIdentityDetailV2#workspace_identity_status}.
	WorkspaceIdentityStatus *string `field:"optional" json:"workspaceIdentityStatus" yaml:"workspaceIdentityStatus"`
}

