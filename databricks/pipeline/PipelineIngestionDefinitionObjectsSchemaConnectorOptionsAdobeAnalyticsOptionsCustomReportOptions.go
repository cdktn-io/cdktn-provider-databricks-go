// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package pipeline


type PipelineIngestionDefinitionObjectsSchemaConnectorOptionsAdobeAnalyticsOptionsCustomReportOptions struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#include_all_report_suites | Pipeline#include_all_report_suites}.
	IncludeAllReportSuites interface{} `field:"required" json:"includeAllReportSuites" yaml:"includeAllReportSuites"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#calculated_metrics | Pipeline#calculated_metrics}.
	CalculatedMetrics *[]*string `field:"optional" json:"calculatedMetrics" yaml:"calculatedMetrics"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#dimensions | Pipeline#dimensions}.
	Dimensions *[]*string `field:"optional" json:"dimensions" yaml:"dimensions"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#include_specific_report_suites | Pipeline#include_specific_report_suites}.
	IncludeSpecificReportSuites *[]*string `field:"optional" json:"includeSpecificReportSuites" yaml:"includeSpecificReportSuites"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#metrics | Pipeline#metrics}.
	Metrics *[]*string `field:"optional" json:"metrics" yaml:"metrics"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#segments | Pipeline#segments}.
	Segments *[]*string `field:"optional" json:"segments" yaml:"segments"`
}

