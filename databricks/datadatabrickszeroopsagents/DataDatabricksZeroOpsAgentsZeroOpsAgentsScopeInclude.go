// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickszeroopsagents


type DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeInclude struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agents#all_accessible | DataDatabricksZeroOpsAgents#all_accessible}.
	AllAccessible *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeAllAccessible `field:"optional" json:"allAccessible" yaml:"allAccessible"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agents#job_id | DataDatabricksZeroOpsAgents#job_id}.
	JobId *string `field:"optional" json:"jobId" yaml:"jobId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agents#owner | DataDatabricksZeroOpsAgents#owner}.
	Owner *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOwner `field:"optional" json:"owner" yaml:"owner"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agents#run_as | DataDatabricksZeroOpsAgents#run_as}.
	RunAs *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeRunAs `field:"optional" json:"runAs" yaml:"runAs"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agents#schema | DataDatabricksZeroOpsAgents#schema}.
	Schema *string `field:"optional" json:"schema" yaml:"schema"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agents#tag | DataDatabricksZeroOpsAgents#tag}.
	Tag *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeTag `field:"optional" json:"tag" yaml:"tag"`
}

