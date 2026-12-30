// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfos


type DataDatabricksPolicyInfosPoliciesServiceBuiltin struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#llm_judge | DataDatabricksPolicyInfos#llm_judge}.
	LlmJudge *DataDatabricksPolicyInfosPoliciesServiceBuiltinLlmJudge `field:"optional" json:"llmJudge" yaml:"llmJudge"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#sensitive_data | DataDatabricksPolicyInfos#sensitive_data}.
	SensitiveData *DataDatabricksPolicyInfosPoliciesServiceBuiltinSensitiveData `field:"optional" json:"sensitiveData" yaml:"sensitiveData"`
}

