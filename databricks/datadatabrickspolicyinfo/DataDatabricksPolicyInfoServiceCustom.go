// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfo


type DataDatabricksPolicyInfoServiceCustom struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#llm_judge | DataDatabricksPolicyInfo#llm_judge}.
	LlmJudge *DataDatabricksPolicyInfoServiceCustomLlmJudge `field:"optional" json:"llmJudge" yaml:"llmJudge"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#python_function | DataDatabricksPolicyInfo#python_function}.
	PythonFunction *DataDatabricksPolicyInfoServiceCustomPythonFunction `field:"optional" json:"pythonFunction" yaml:"pythonFunction"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#sql_function | DataDatabricksPolicyInfo#sql_function}.
	SqlFunction *DataDatabricksPolicyInfoServiceCustomSqlFunction `field:"optional" json:"sqlFunction" yaml:"sqlFunction"`
}

