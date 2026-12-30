// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package zeroopsagentnotificationsubscription


type ZeroOpsAgentNotificationSubscriptionEventSubscriptions struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent_notification_subscription#event_type | ZeroOpsAgentNotificationSubscription#event_type}.
	EventType *string `field:"required" json:"eventType" yaml:"eventType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent_notification_subscription#receivers | ZeroOpsAgentNotificationSubscription#receivers}.
	Receivers interface{} `field:"required" json:"receivers" yaml:"receivers"`
}

