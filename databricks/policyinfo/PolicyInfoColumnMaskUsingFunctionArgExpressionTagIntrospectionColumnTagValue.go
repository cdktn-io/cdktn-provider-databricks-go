// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policyinfo


type PolicyInfoColumnMaskUsingFunctionArgExpressionTagIntrospectionColumnTagValue struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#column_alias | PolicyInfo#column_alias}.
	ColumnAlias *string `field:"required" json:"columnAlias" yaml:"columnAlias"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#tag_key | PolicyInfo#tag_key}.
	TagKey *string `field:"required" json:"tagKey" yaml:"tagKey"`
}

