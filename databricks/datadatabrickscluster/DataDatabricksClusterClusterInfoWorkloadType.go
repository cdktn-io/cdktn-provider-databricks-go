// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickscluster


type DataDatabricksClusterClusterInfoWorkloadType struct {
	// clients block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/cluster#clients | DataDatabricksCluster#clients}
	Clients *DataDatabricksClusterClusterInfoWorkloadTypeClients `field:"required" json:"clients" yaml:"clients"`
}

