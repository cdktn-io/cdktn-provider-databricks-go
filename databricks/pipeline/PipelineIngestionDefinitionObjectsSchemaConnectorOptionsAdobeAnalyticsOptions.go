// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package pipeline


type PipelineIngestionDefinitionObjectsSchemaConnectorOptionsAdobeAnalyticsOptions struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#aggregation_window | Pipeline#aggregation_window}.
	AggregationWindow *string `field:"required" json:"aggregationWindow" yaml:"aggregationWindow"`
	// custom_report_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#custom_report_options | Pipeline#custom_report_options}
	CustomReportOptions *PipelineIngestionDefinitionObjectsSchemaConnectorOptionsAdobeAnalyticsOptionsCustomReportOptions `field:"required" json:"customReportOptions" yaml:"customReportOptions"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#sync_start_date | Pipeline#sync_start_date}.
	SyncStartDate *string `field:"required" json:"syncStartDate" yaml:"syncStartDate"`
}

