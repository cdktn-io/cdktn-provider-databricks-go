// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickszeroopsagentnotificationsubscription


type DataDatabricksZeroOpsAgentNotificationSubscriptionEventSubscriptions struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent_notification_subscription#event_type | DataDatabricksZeroOpsAgentNotificationSubscription#event_type}.
	EventType *string `field:"required" json:"eventType" yaml:"eventType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/zero_ops_agent_notification_subscription#receivers | DataDatabricksZeroOpsAgentNotificationSubscription#receivers}.
	Receivers interface{} `field:"required" json:"receivers" yaml:"receivers"`
}

