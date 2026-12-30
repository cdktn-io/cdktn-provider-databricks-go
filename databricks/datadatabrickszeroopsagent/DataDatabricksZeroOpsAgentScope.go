// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickszeroopsagent


type DataDatabricksZeroOpsAgentScope struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#exclude | DataDatabricksZeroOpsAgent#exclude}.
	Exclude interface{} `field:"optional" json:"exclude" yaml:"exclude"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#include | DataDatabricksZeroOpsAgent#include}.
	Include interface{} `field:"optional" json:"include" yaml:"include"`
}

