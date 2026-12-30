// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaigatewaymodelproviderservice


type DataDatabricksAiGatewayModelProviderServiceConfigGeminiEnterpriseDirect struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_gateway_model_provider_service#api_key | DataDatabricksAiGatewayModelProviderService#api_key}.
	ApiKey *DataDatabricksAiGatewayModelProviderServiceConfigGeminiEnterpriseDirectApiKey `field:"optional" json:"apiKey" yaml:"apiKey"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_gateway_model_provider_service#project_id | DataDatabricksAiGatewayModelProviderService#project_id}.
	ProjectId *string `field:"optional" json:"projectId" yaml:"projectId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_gateway_model_provider_service#region | DataDatabricksAiGatewayModelProviderService#region}.
	Region *string `field:"optional" json:"region" yaml:"region"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_gateway_model_provider_service#service_credential | DataDatabricksAiGatewayModelProviderService#service_credential}.
	ServiceCredential *DataDatabricksAiGatewayModelProviderServiceConfigGeminiEnterpriseDirectServiceCredential `field:"optional" json:"serviceCredential" yaml:"serviceCredential"`
}

