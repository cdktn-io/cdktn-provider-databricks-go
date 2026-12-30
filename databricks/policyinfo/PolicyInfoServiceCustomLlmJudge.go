// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policyinfo


type PolicyInfoServiceCustomLlmJudge struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#action | PolicyInfo#action}.
	Action *string `field:"required" json:"action" yaml:"action"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#model_service_name | PolicyInfo#model_service_name}.
	ModelServiceName *string `field:"required" json:"modelServiceName" yaml:"modelServiceName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#prompt | PolicyInfo#prompt}.
	Prompt *string `field:"required" json:"prompt" yaml:"prompt"`
}

