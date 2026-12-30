// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchdatasource


type DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormat struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#csv | DataDatabricksLakewatchDatasource#csv}.
	Csv *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsv `field:"optional" json:"csv" yaml:"csv"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#json_object | DataDatabricksLakewatchDatasource#json_object}.
	JsonObject *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObject `field:"optional" json:"jsonObject" yaml:"jsonObject"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#json_string | DataDatabricksLakewatchDatasource#json_string}.
	JsonString *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonString `field:"optional" json:"jsonString" yaml:"jsonString"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#xml | DataDatabricksLakewatchDatasource#xml}.
	Xml *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXml `field:"optional" json:"xml" yaml:"xml"`
}

