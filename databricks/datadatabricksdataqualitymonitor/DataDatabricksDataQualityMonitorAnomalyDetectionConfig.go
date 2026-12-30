// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksdataqualitymonitor


type DataDatabricksDataQualityMonitorAnomalyDetectionConfig struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/data_quality_monitor#excluded_table_full_names | DataDatabricksDataQualityMonitor#excluded_table_full_names}.
	ExcludedTableFullNames *[]*string `field:"optional" json:"excludedTableFullNames" yaml:"excludedTableFullNames"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/data_quality_monitor#notification_settings | DataDatabricksDataQualityMonitor#notification_settings}.
	NotificationSettings *DataDatabricksDataQualityMonitorAnomalyDetectionConfigNotificationSettings `field:"optional" json:"notificationSettings" yaml:"notificationSettings"`
}

