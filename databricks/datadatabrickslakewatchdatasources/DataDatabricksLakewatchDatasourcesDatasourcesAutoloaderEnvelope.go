// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchdatasources


type DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelope struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasources#cloud_watch_logs | DataDatabricksLakewatchDatasources#cloud_watch_logs}.
	CloudWatchLogs *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCloudWatchLogs `field:"optional" json:"cloudWatchLogs" yaml:"cloudWatchLogs"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasources#cribl | DataDatabricksLakewatchDatasources#cribl}.
	Cribl *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCribl `field:"optional" json:"cribl" yaml:"cribl"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasources#json_array | DataDatabricksLakewatchDatasources#json_array}.
	JsonArray *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeJsonArray `field:"optional" json:"jsonArray" yaml:"jsonArray"`
}

