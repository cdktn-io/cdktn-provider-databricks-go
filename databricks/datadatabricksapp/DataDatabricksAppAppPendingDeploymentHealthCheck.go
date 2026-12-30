// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksapp


type DataDatabricksAppAppPendingDeploymentHealthCheck struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/app#path | DataDatabricksApp#path}.
	Path *string `field:"optional" json:"path" yaml:"path"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/app#timeout | DataDatabricksApp#timeout}.
	Timeout *string `field:"optional" json:"timeout" yaml:"timeout"`
}

