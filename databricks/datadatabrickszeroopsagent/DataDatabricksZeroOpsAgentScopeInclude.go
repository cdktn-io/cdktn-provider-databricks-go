// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickszeroopsagent


type DataDatabricksZeroOpsAgentScopeInclude struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#all_accessible | DataDatabricksZeroOpsAgent#all_accessible}.
	AllAccessible *DataDatabricksZeroOpsAgentScopeIncludeAllAccessible `field:"optional" json:"allAccessible" yaml:"allAccessible"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#job_id | DataDatabricksZeroOpsAgent#job_id}.
	JobId *string `field:"optional" json:"jobId" yaml:"jobId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#owner | DataDatabricksZeroOpsAgent#owner}.
	Owner *DataDatabricksZeroOpsAgentScopeIncludeOwner `field:"optional" json:"owner" yaml:"owner"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#run_as | DataDatabricksZeroOpsAgent#run_as}.
	RunAs *DataDatabricksZeroOpsAgentScopeIncludeRunAs `field:"optional" json:"runAs" yaml:"runAs"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#schema | DataDatabricksZeroOpsAgent#schema}.
	Schema *string `field:"optional" json:"schema" yaml:"schema"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#tag | DataDatabricksZeroOpsAgent#tag}.
	Tag *DataDatabricksZeroOpsAgentScopeIncludeTag `field:"optional" json:"tag" yaml:"tag"`
}

