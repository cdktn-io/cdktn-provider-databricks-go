// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package genieagent


type GenieAgentDefinitionInstructionsSqlSnippets struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/genie_agent#expressions | GenieAgent#expressions}.
	Expressions interface{} `field:"optional" json:"expressions" yaml:"expressions"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/genie_agent#filters | GenieAgent#filters}.
	Filters interface{} `field:"optional" json:"filters" yaml:"filters"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/genie_agent#measures | GenieAgent#measures}.
	Measures interface{} `field:"optional" json:"measures" yaml:"measures"`
}

