// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksjob


type DataDatabricksJobJobSettingsSettingsTaskForEachTaskTaskDashboardTaskSubscription struct {
	// attachment block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#attachment | DataDatabricksJob#attachment}
	Attachment *DataDatabricksJobJobSettingsSettingsTaskForEachTaskTaskDashboardTaskSubscriptionAttachment `field:"optional" json:"attachment" yaml:"attachment"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#custom_subject | DataDatabricksJob#custom_subject}.
	CustomSubject *string `field:"optional" json:"customSubject" yaml:"customSubject"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#paused | DataDatabricksJob#paused}.
	Paused interface{} `field:"optional" json:"paused" yaml:"paused"`
	// subscribers block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#subscribers | DataDatabricksJob#subscribers}
	Subscribers interface{} `field:"optional" json:"subscribers" yaml:"subscribers"`
}

