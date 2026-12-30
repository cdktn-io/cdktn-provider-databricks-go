// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchdatasource


type LakewatchDatasourceHealthChecks struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#no_data_check | LakewatchDatasource#no_data_check}.
	NoDataCheck *LakewatchDatasourceHealthChecksNoDataCheck `field:"optional" json:"noDataCheck" yaml:"noDataCheck"`
}

