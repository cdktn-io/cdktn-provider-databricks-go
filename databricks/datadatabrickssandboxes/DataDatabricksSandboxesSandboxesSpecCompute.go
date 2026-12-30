// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickssandboxes


type DataDatabricksSandboxesSandboxesSpecCompute struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandboxes#cpu | DataDatabricksSandboxes#cpu}.
	Cpu *float64 `field:"optional" json:"cpu" yaml:"cpu"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandboxes#inactivity_timeout | DataDatabricksSandboxes#inactivity_timeout}.
	InactivityTimeout *string `field:"optional" json:"inactivityTimeout" yaml:"inactivityTimeout"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandboxes#memory_mib | DataDatabricksSandboxes#memory_mib}.
	MemoryMib *float64 `field:"optional" json:"memoryMib" yaml:"memoryMib"`
}

