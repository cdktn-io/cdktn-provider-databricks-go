// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchdatasources


type DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormat struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasources#csv | DataDatabricksLakewatchDatasources#csv}.
	Csv *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatCsv `field:"optional" json:"csv" yaml:"csv"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasources#json_object | DataDatabricksLakewatchDatasources#json_object}.
	JsonObject *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonObject `field:"optional" json:"jsonObject" yaml:"jsonObject"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasources#json_string | DataDatabricksLakewatchDatasources#json_string}.
	JsonString *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonString `field:"optional" json:"jsonString" yaml:"jsonString"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasources#xml | DataDatabricksLakewatchDatasources#xml}.
	Xml *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatXml `field:"optional" json:"xml" yaml:"xml"`
}

