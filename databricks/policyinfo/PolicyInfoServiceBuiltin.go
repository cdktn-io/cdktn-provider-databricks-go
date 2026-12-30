// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policyinfo


type PolicyInfoServiceBuiltin struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#llm_judge | PolicyInfo#llm_judge}.
	LlmJudge *PolicyInfoServiceBuiltinLlmJudge `field:"optional" json:"llmJudge" yaml:"llmJudge"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#sensitive_data | PolicyInfo#sensitive_data}.
	SensitiveData *PolicyInfoServiceBuiltinSensitiveData `field:"optional" json:"sensitiveData" yaml:"sensitiveData"`
}

