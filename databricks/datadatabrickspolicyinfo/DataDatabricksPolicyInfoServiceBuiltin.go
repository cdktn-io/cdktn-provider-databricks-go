// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfo


type DataDatabricksPolicyInfoServiceBuiltin struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#llm_judge | DataDatabricksPolicyInfo#llm_judge}.
	LlmJudge *DataDatabricksPolicyInfoServiceBuiltinLlmJudge `field:"optional" json:"llmJudge" yaml:"llmJudge"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#sensitive_data | DataDatabricksPolicyInfo#sensitive_data}.
	SensitiveData *DataDatabricksPolicyInfoServiceBuiltinSensitiveData `field:"optional" json:"sensitiveData" yaml:"sensitiveData"`
}

