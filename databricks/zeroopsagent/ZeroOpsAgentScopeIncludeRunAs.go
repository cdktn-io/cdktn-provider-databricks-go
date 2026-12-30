// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package zeroopsagent


type ZeroOpsAgentScopeIncludeRunAs struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#resource_types | ZeroOpsAgent#resource_types}.
	ResourceTypes *[]*string `field:"optional" json:"resourceTypes" yaml:"resourceTypes"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#service_principal_name | ZeroOpsAgent#service_principal_name}.
	ServicePrincipalName *string `field:"optional" json:"servicePrincipalName" yaml:"servicePrincipalName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#user_name | ZeroOpsAgent#user_name}.
	UserName *string `field:"optional" json:"userName" yaml:"userName"`
}

