// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksdataqualitymonitors


type DataDatabricksDataQualityMonitorsMonitorsAnomalyDetectionConfig struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/data_quality_monitors#excluded_table_full_names | DataDatabricksDataQualityMonitors#excluded_table_full_names}.
	ExcludedTableFullNames *[]*string `field:"optional" json:"excludedTableFullNames" yaml:"excludedTableFullNames"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/data_quality_monitors#notification_settings | DataDatabricksDataQualityMonitors#notification_settings}.
	NotificationSettings *DataDatabricksDataQualityMonitorsMonitorsAnomalyDetectionConfigNotificationSettings `field:"optional" json:"notificationSettings" yaml:"notificationSettings"`
}

