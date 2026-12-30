// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package notificationdestination


type NotificationDestinationConfigAsanaRuleTrigger struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#anchor_task_gid | NotificationDestination#anchor_task_gid}.
	AnchorTaskGid *string `field:"optional" json:"anchorTaskGid" yaml:"anchorTaskGid"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#rule_trigger_gid | NotificationDestination#rule_trigger_gid}.
	RuleTriggerGid *string `field:"optional" json:"ruleTriggerGid" yaml:"ruleTriggerGid"`
}

