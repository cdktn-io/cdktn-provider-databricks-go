// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfos


type DataDatabricksPolicyInfosPoliciesServiceCustom struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#llm_judge | DataDatabricksPolicyInfos#llm_judge}.
	LlmJudge *DataDatabricksPolicyInfosPoliciesServiceCustomLlmJudge `field:"optional" json:"llmJudge" yaml:"llmJudge"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#python_function | DataDatabricksPolicyInfos#python_function}.
	PythonFunction *DataDatabricksPolicyInfosPoliciesServiceCustomPythonFunction `field:"optional" json:"pythonFunction" yaml:"pythonFunction"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#sql_function | DataDatabricksPolicyInfos#sql_function}.
	SqlFunction *DataDatabricksPolicyInfosPoliciesServiceCustomSqlFunction `field:"optional" json:"sqlFunction" yaml:"sqlFunction"`
}

