// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package supervisoragenttool


type SupervisorAgentToolUcConnection struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/supervisor_agent_tool#name | SupervisorAgentTool#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
}

