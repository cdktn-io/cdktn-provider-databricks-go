// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchdatasources


type DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCribl struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasources#input_format | DataDatabricksLakewatchDatasources#input_format}.
	InputFormat *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormat `field:"required" json:"inputFormat" yaml:"inputFormat"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasources#header_retention | DataDatabricksLakewatchDatasources#header_retention}.
	HeaderRetention interface{} `field:"optional" json:"headerRetention" yaml:"headerRetention"`
}

