// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickszeroopsagent


type DataDatabricksZeroOpsAgentScopeIncludeTag struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#key | DataDatabricksZeroOpsAgent#key}.
	Key *string `field:"required" json:"key" yaml:"key"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#resource_types | DataDatabricksZeroOpsAgent#resource_types}.
	ResourceTypes *[]*string `field:"optional" json:"resourceTypes" yaml:"resourceTypes"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent#value | DataDatabricksZeroOpsAgent#value}.
	Value *string `field:"optional" json:"value" yaml:"value"`
}

