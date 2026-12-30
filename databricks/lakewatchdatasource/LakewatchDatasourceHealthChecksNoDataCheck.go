// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchdatasource


type LakewatchDatasourceHealthChecksNoDataCheck struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#enabled | LakewatchDatasource#enabled}.
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#threshold | LakewatchDatasource#threshold}.
	Threshold *string `field:"optional" json:"threshold" yaml:"threshold"`
}

