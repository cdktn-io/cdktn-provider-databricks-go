// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package pipeline


type PipelineIngestionDefinitionObjectsTableConnectorOptions struct {
	// adobe_analytics_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#adobe_analytics_options | Pipeline#adobe_analytics_options}
	AdobeAnalyticsOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsAdobeAnalyticsOptions `field:"optional" json:"adobeAnalyticsOptions" yaml:"adobeAnalyticsOptions"`
	// api_source_connector_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#api_source_connector_options | Pipeline#api_source_connector_options}
	ApiSourceConnectorOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsApiSourceConnectorOptions `field:"optional" json:"apiSourceConnectorOptions" yaml:"apiSourceConnectorOptions"`
	// confluence_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#confluence_options | Pipeline#confluence_options}
	ConfluenceOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsConfluenceOptions `field:"optional" json:"confluenceOptions" yaml:"confluenceOptions"`
	// gdrive_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#gdrive_options | Pipeline#gdrive_options}
	GdriveOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsGdriveOptions `field:"optional" json:"gdriveOptions" yaml:"gdriveOptions"`
	// google_ads_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#google_ads_options | Pipeline#google_ads_options}
	GoogleAdsOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsGoogleAdsOptions `field:"optional" json:"googleAdsOptions" yaml:"googleAdsOptions"`
	// jira_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#jira_options | Pipeline#jira_options}
	JiraOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsJiraOptions `field:"optional" json:"jiraOptions" yaml:"jiraOptions"`
	// kafka_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#kafka_options | Pipeline#kafka_options}
	KafkaOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsKafkaOptions `field:"optional" json:"kafkaOptions" yaml:"kafkaOptions"`
	// linkedin_ads_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#linkedin_ads_options | Pipeline#linkedin_ads_options}
	LinkedinAdsOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsLinkedinAdsOptions `field:"optional" json:"linkedinAdsOptions" yaml:"linkedinAdsOptions"`
	// marketo_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#marketo_options | Pipeline#marketo_options}
	MarketoOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsMarketoOptions `field:"optional" json:"marketoOptions" yaml:"marketoOptions"`
	// meta_ads_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#meta_ads_options | Pipeline#meta_ads_options}
	MetaAdsOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsMetaAdsOptions `field:"optional" json:"metaAdsOptions" yaml:"metaAdsOptions"`
	// onedrive_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#onedrive_options | Pipeline#onedrive_options}
	OnedriveOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsOnedriveOptions `field:"optional" json:"onedriveOptions" yaml:"onedriveOptions"`
	// outlook_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#outlook_options | Pipeline#outlook_options}
	OutlookOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsOutlookOptions `field:"optional" json:"outlookOptions" yaml:"outlookOptions"`
	// rabbitmq_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#rabbitmq_options | Pipeline#rabbitmq_options}
	RabbitmqOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsRabbitmqOptions `field:"optional" json:"rabbitmqOptions" yaml:"rabbitmqOptions"`
	// reddit_ads_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#reddit_ads_options | Pipeline#reddit_ads_options}
	RedditAdsOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsRedditAdsOptions `field:"optional" json:"redditAdsOptions" yaml:"redditAdsOptions"`
	// sharepoint_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#sharepoint_options | Pipeline#sharepoint_options}
	SharepointOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsSharepointOptions `field:"optional" json:"sharepointOptions" yaml:"sharepointOptions"`
	// smartsheet_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#smartsheet_options | Pipeline#smartsheet_options}
	SmartsheetOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsSmartsheetOptions `field:"optional" json:"smartsheetOptions" yaml:"smartsheetOptions"`
	// tiktok_ads_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#tiktok_ads_options | Pipeline#tiktok_ads_options}
	TiktokAdsOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsTiktokAdsOptions `field:"optional" json:"tiktokAdsOptions" yaml:"tiktokAdsOptions"`
	// zendesk_support_options block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#zendesk_support_options | Pipeline#zendesk_support_options}
	ZendeskSupportOptions *PipelineIngestionDefinitionObjectsTableConnectorOptionsZendeskSupportOptions `field:"optional" json:"zendeskSupportOptions" yaml:"zendeskSupportOptions"`
}

