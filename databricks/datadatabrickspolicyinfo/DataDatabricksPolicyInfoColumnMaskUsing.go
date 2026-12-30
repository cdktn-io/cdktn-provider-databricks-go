// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfo


type DataDatabricksPolicyInfoColumnMaskUsing struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#alias | DataDatabricksPolicyInfo#alias}.
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#constant | DataDatabricksPolicyInfo#constant}.
	Constant *string `field:"optional" json:"constant" yaml:"constant"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#function_arg_expression | DataDatabricksPolicyInfo#function_arg_expression}.
	FunctionArgExpression *DataDatabricksPolicyInfoColumnMaskUsingFunctionArgExpression `field:"optional" json:"functionArgExpression" yaml:"functionArgExpression"`
}

