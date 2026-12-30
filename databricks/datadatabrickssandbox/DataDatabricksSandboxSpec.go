// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickssandbox


type DataDatabricksSandboxSpec struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandbox#compute | DataDatabricksSandbox#compute}.
	Compute *DataDatabricksSandboxSpecCompute `field:"optional" json:"compute" yaml:"compute"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandbox#environment | DataDatabricksSandbox#environment}.
	Environment *DataDatabricksSandboxSpecEnvironment `field:"optional" json:"environment" yaml:"environment"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandbox#identity | DataDatabricksSandbox#identity}.
	Identity *DataDatabricksSandboxSpecIdentity `field:"optional" json:"identity" yaml:"identity"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandbox#network | DataDatabricksSandbox#network}.
	Network *DataDatabricksSandboxSpecNetwork `field:"optional" json:"network" yaml:"network"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/sandbox#storage | DataDatabricksSandbox#storage}.
	Storage *DataDatabricksSandboxSpecStorage `field:"optional" json:"storage" yaml:"storage"`
}

