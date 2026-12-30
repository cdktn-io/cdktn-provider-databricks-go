// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policyinfo


type PolicyInfoServiceCustom struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#llm_judge | PolicyInfo#llm_judge}.
	LlmJudge *PolicyInfoServiceCustomLlmJudge `field:"optional" json:"llmJudge" yaml:"llmJudge"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#python_function | PolicyInfo#python_function}.
	PythonFunction *PolicyInfoServiceCustomPythonFunction `field:"optional" json:"pythonFunction" yaml:"pythonFunction"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#sql_function | PolicyInfo#sql_function}.
	SqlFunction *PolicyInfoServiceCustomSqlFunction `field:"optional" json:"sqlFunction" yaml:"sqlFunction"`
}

