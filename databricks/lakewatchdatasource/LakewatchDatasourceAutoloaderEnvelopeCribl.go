// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchdatasource


type LakewatchDatasourceAutoloaderEnvelopeCribl struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#input_format | LakewatchDatasource#input_format}.
	InputFormat *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormat `field:"required" json:"inputFormat" yaml:"inputFormat"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#header_retention | LakewatchDatasource#header_retention}.
	HeaderRetention interface{} `field:"optional" json:"headerRetention" yaml:"headerRetention"`
}

