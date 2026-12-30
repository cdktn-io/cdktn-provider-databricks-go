// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfos


type DataDatabricksPolicyInfosPoliciesGovernedTags struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#tag_key | DataDatabricksPolicyInfos#tag_key}.
	TagKey *string `field:"required" json:"tagKey" yaml:"tagKey"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#tag_value | DataDatabricksPolicyInfos#tag_value}.
	TagValue *string `field:"optional" json:"tagValue" yaml:"tagValue"`
}

