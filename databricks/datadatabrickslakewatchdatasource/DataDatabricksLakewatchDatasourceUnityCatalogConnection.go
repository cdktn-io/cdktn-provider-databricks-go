// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchdatasource


type DataDatabricksLakewatchDatasourceUnityCatalogConnection struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#connection_name | DataDatabricksLakewatchDatasource#connection_name}.
	ConnectionName *string `field:"required" json:"connectionName" yaml:"connectionName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#configuration | DataDatabricksLakewatchDatasource#configuration}.
	Configuration *map[string]*string `field:"optional" json:"configuration" yaml:"configuration"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#ingest_historical_data | DataDatabricksLakewatchDatasource#ingest_historical_data}.
	IngestHistoricalData interface{} `field:"optional" json:"ingestHistoricalData" yaml:"ingestHistoricalData"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#start_time | DataDatabricksLakewatchDatasource#start_time}.
	StartTime *string `field:"optional" json:"startTime" yaml:"startTime"`
}

