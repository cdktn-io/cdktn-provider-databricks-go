// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package zeroopsagent


type ZeroOpsAgentScopeIncludeTag struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#key | ZeroOpsAgent#key}.
	Key *string `field:"required" json:"key" yaml:"key"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#resource_types | ZeroOpsAgent#resource_types}.
	ResourceTypes *[]*string `field:"optional" json:"resourceTypes" yaml:"resourceTypes"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#value | ZeroOpsAgent#value}.
	Value *string `field:"optional" json:"value" yaml:"value"`
}

