// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package zeroopsagent


type ZeroOpsAgentScopeInclude struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#all_accessible | ZeroOpsAgent#all_accessible}.
	AllAccessible *ZeroOpsAgentScopeIncludeAllAccessible `field:"optional" json:"allAccessible" yaml:"allAccessible"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#job_id | ZeroOpsAgent#job_id}.
	JobId *string `field:"optional" json:"jobId" yaml:"jobId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#owner | ZeroOpsAgent#owner}.
	Owner *ZeroOpsAgentScopeIncludeOwner `field:"optional" json:"owner" yaml:"owner"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#run_as | ZeroOpsAgent#run_as}.
	RunAs *ZeroOpsAgentScopeIncludeRunAs `field:"optional" json:"runAs" yaml:"runAs"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#schema | ZeroOpsAgent#schema}.
	Schema *string `field:"optional" json:"schema" yaml:"schema"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#tag | ZeroOpsAgent#tag}.
	Tag *ZeroOpsAgentScopeIncludeTag `field:"optional" json:"tag" yaml:"tag"`
}

