// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchdatasource


type LakewatchDatasourceAutoloaderEnvelopeCriblInputFormat struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#csv | LakewatchDatasource#csv}.
	Csv *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsv `field:"optional" json:"csv" yaml:"csv"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#json_object | LakewatchDatasource#json_object}.
	JsonObject *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObject `field:"optional" json:"jsonObject" yaml:"jsonObject"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#json_string | LakewatchDatasource#json_string}.
	JsonString *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonString `field:"optional" json:"jsonString" yaml:"jsonString"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#xml | LakewatchDatasource#xml}.
	Xml *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXml `field:"optional" json:"xml" yaml:"xml"`
}

