// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaigatewaymodelproviderservices


type DataDatabricksAiGatewayModelProviderServicesModelProviderServicesConfigMicrosoftFoundryDirectEntraServicePrincipalClientSecret struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_gateway_model_provider_services#plaintext | DataDatabricksAiGatewayModelProviderServices#plaintext}.
	Plaintext *string `field:"optional" json:"plaintext" yaml:"plaintext"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_gateway_model_provider_services#secret_reference | DataDatabricksAiGatewayModelProviderServices#secret_reference}.
	SecretReference *DataDatabricksAiGatewayModelProviderServicesModelProviderServicesConfigMicrosoftFoundryDirectEntraServicePrincipalClientSecretSecretReference `field:"optional" json:"secretReference" yaml:"secretReference"`
}

