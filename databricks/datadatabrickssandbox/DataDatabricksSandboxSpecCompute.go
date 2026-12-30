// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickssandbox


type DataDatabricksSandboxSpecCompute struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandbox#cpu | DataDatabricksSandbox#cpu}.
	Cpu *float64 `field:"optional" json:"cpu" yaml:"cpu"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandbox#inactivity_timeout | DataDatabricksSandbox#inactivity_timeout}.
	InactivityTimeout *string `field:"optional" json:"inactivityTimeout" yaml:"inactivityTimeout"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandbox#memory_mib | DataDatabricksSandbox#memory_mib}.
	MemoryMib *float64 `field:"optional" json:"memoryMib" yaml:"memoryMib"`
}

