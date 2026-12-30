// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksdatabaseinstance


type DataDatabricksDatabaseInstanceParentInstanceRef struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/database_instance#branch_time | DataDatabricksDatabaseInstance#branch_time}.
	BranchTime *string `field:"optional" json:"branchTime" yaml:"branchTime"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/database_instance#lsn | DataDatabricksDatabaseInstance#lsn}.
	Lsn *string `field:"optional" json:"lsn" yaml:"lsn"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/database_instance#name | DataDatabricksDatabaseInstance#name}.
	Name *string `field:"optional" json:"name" yaml:"name"`
}

