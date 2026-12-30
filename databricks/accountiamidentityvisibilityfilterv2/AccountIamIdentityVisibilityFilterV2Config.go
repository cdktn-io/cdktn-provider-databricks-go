// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package accountiamidentityvisibilityfilterv2

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AccountIamIdentityVisibilityFilterV2Config struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_iam_identity_visibility_filter_v2#parent | AccountIamIdentityVisibilityFilterV2#parent}.
	Parent *string `field:"required" json:"parent" yaml:"parent"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_iam_identity_visibility_filter_v2#principal_type | AccountIamIdentityVisibilityFilterV2#principal_type}.
	PrincipalType *string `field:"required" json:"principalType" yaml:"principalType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_iam_identity_visibility_filter_v2#exact | AccountIamIdentityVisibilityFilterV2#exact}.
	Exact *AccountIamIdentityVisibilityFilterV2Exact `field:"optional" json:"exact" yaml:"exact"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_iam_identity_visibility_filter_v2#identity_visibility_filter_id | AccountIamIdentityVisibilityFilterV2#identity_visibility_filter_id}.
	IdentityVisibilityFilterId *string `field:"optional" json:"identityVisibilityFilterId" yaml:"identityVisibilityFilterId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_iam_identity_visibility_filter_v2#prefix | AccountIamIdentityVisibilityFilterV2#prefix}.
	Prefix *AccountIamIdentityVisibilityFilterV2Prefix `field:"optional" json:"prefix" yaml:"prefix"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/account_iam_identity_visibility_filter_v2#regex | AccountIamIdentityVisibilityFilterV2#regex}.
	Regex *AccountIamIdentityVisibilityFilterV2Regex `field:"optional" json:"regex" yaml:"regex"`
}

