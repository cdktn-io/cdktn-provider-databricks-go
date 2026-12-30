// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package notificationdestination


type NotificationDestinationConfigAsana struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#personal_access_token | NotificationDestination#personal_access_token}.
	PersonalAccessToken *string `field:"optional" json:"personalAccessToken" yaml:"personalAccessToken"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#personal_access_token_set | NotificationDestination#personal_access_token_set}.
	PersonalAccessTokenSet interface{} `field:"optional" json:"personalAccessTokenSet" yaml:"personalAccessTokenSet"`
	// rule_trigger block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#rule_trigger | NotificationDestination#rule_trigger}
	RuleTrigger *NotificationDestinationConfigAsanaRuleTrigger `field:"optional" json:"ruleTrigger" yaml:"ruleTrigger"`
	// task_creation block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#task_creation | NotificationDestination#task_creation}
	TaskCreation *NotificationDestinationConfigAsanaTaskCreation `field:"optional" json:"taskCreation" yaml:"taskCreation"`
}

