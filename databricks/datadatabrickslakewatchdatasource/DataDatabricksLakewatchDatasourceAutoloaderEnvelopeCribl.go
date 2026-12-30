// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchdatasource


type DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCribl struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#input_format | DataDatabricksLakewatchDatasource#input_format}.
	InputFormat *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormat `field:"required" json:"inputFormat" yaml:"inputFormat"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#header_retention | DataDatabricksLakewatchDatasource#header_retention}.
	HeaderRetention interface{} `field:"optional" json:"headerRetention" yaml:"headerRetention"`
}

