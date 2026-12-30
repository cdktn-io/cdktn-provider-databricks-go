// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package notificationdestination


type NotificationDestinationConfigServiceNow struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#oauth_client_id | NotificationDestination#oauth_client_id}.
	OauthClientId *string `field:"optional" json:"oauthClientId" yaml:"oauthClientId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#oauth_client_id_set | NotificationDestination#oauth_client_id_set}.
	OauthClientIdSet interface{} `field:"optional" json:"oauthClientIdSet" yaml:"oauthClientIdSet"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#oauth_client_secret | NotificationDestination#oauth_client_secret}.
	OauthClientSecret *string `field:"optional" json:"oauthClientSecret" yaml:"oauthClientSecret"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#oauth_client_secret_set | NotificationDestination#oauth_client_secret_set}.
	OauthClientSecretSet interface{} `field:"optional" json:"oauthClientSecretSet" yaml:"oauthClientSecretSet"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#oauth_token_url | NotificationDestination#oauth_token_url}.
	OauthTokenUrl *string `field:"optional" json:"oauthTokenUrl" yaml:"oauthTokenUrl"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#oauth_token_url_set | NotificationDestination#oauth_token_url_set}.
	OauthTokenUrlSet interface{} `field:"optional" json:"oauthTokenUrlSet" yaml:"oauthTokenUrlSet"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#table_scope | NotificationDestination#table_scope}.
	TableScope *string `field:"optional" json:"tableScope" yaml:"tableScope"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#url | NotificationDestination#url}.
	Url *string `field:"optional" json:"url" yaml:"url"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/notification_destination#url_set | NotificationDestination#url_set}.
	UrlSet interface{} `field:"optional" json:"urlSet" yaml:"urlSet"`
}

