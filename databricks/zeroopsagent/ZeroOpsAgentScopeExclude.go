// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package zeroopsagent


type ZeroOpsAgentScopeExclude struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#job_id | ZeroOpsAgent#job_id}.
	JobId *string `field:"optional" json:"jobId" yaml:"jobId"`
}

