// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickszeroopsagents


type DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeRunAs struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agents#resource_types | DataDatabricksZeroOpsAgents#resource_types}.
	ResourceTypes *[]*string `field:"optional" json:"resourceTypes" yaml:"resourceTypes"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agents#service_principal_name | DataDatabricksZeroOpsAgents#service_principal_name}.
	ServicePrincipalName *string `field:"optional" json:"servicePrincipalName" yaml:"servicePrincipalName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agents#user_name | DataDatabricksZeroOpsAgents#user_name}.
	UserName *string `field:"optional" json:"userName" yaml:"userName"`
}

