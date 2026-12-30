// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfo


type DataDatabricksPolicyInfoServiceCustomLlmJudge struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#action | DataDatabricksPolicyInfo#action}.
	Action *string `field:"required" json:"action" yaml:"action"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#model_service_name | DataDatabricksPolicyInfo#model_service_name}.
	ModelServiceName *string `field:"required" json:"modelServiceName" yaml:"modelServiceName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#prompt | DataDatabricksPolicyInfo#prompt}.
	Prompt *string `field:"required" json:"prompt" yaml:"prompt"`
}

