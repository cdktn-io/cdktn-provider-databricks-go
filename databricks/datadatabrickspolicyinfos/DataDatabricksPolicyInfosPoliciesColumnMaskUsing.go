// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfos


type DataDatabricksPolicyInfosPoliciesColumnMaskUsing struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#alias | DataDatabricksPolicyInfos#alias}.
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#constant | DataDatabricksPolicyInfos#constant}.
	Constant *string `field:"optional" json:"constant" yaml:"constant"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#function_arg_expression | DataDatabricksPolicyInfos#function_arg_expression}.
	FunctionArgExpression *DataDatabricksPolicyInfosPoliciesColumnMaskUsingFunctionArgExpression `field:"optional" json:"functionArgExpression" yaml:"functionArgExpression"`
}

