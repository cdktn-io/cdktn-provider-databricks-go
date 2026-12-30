// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package recipient

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type RecipientConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#authentication_type | Recipient#authentication_type}.
	AuthenticationType *string `field:"required" json:"authenticationType" yaml:"authenticationType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#name | Recipient#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#allowed_acceptance_types | Recipient#allowed_acceptance_types}.
	AllowedAcceptanceTypes *[]*string `field:"optional" json:"allowedAcceptanceTypes" yaml:"allowedAcceptanceTypes"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#allowed_data_recipient_global_metastore_ids | Recipient#allowed_data_recipient_global_metastore_ids}.
	AllowedDataRecipientGlobalMetastoreIds *[]*string `field:"optional" json:"allowedDataRecipientGlobalMetastoreIds" yaml:"allowedDataRecipientGlobalMetastoreIds"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#comment | Recipient#comment}.
	Comment *string `field:"optional" json:"comment" yaml:"comment"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#data_recipient_global_metastore_id | Recipient#data_recipient_global_metastore_id}.
	DataRecipientGlobalMetastoreId *string `field:"optional" json:"dataRecipientGlobalMetastoreId" yaml:"dataRecipientGlobalMetastoreId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#email | Recipient#email}.
	Email *string `field:"optional" json:"email" yaml:"email"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#expiration_time | Recipient#expiration_time}.
	ExpirationTime *float64 `field:"optional" json:"expirationTime" yaml:"expirationTime"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#id | Recipient#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// ip_access_list block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#ip_access_list | Recipient#ip_access_list}
	IpAccessList *RecipientIpAccessListStruct `field:"optional" json:"ipAccessList" yaml:"ipAccessList"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#owner | Recipient#owner}.
	Owner *string `field:"optional" json:"owner" yaml:"owner"`
	// properties_kvpairs block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#properties_kvpairs | Recipient#properties_kvpairs}
	PropertiesKvpairs *RecipientPropertiesKvpairs `field:"optional" json:"propertiesKvpairs" yaml:"propertiesKvpairs"`
	// provider_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#provider_config | Recipient#provider_config}
	ProviderConfig *RecipientProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#secure_connect_enablement | Recipient#secure_connect_enablement}.
	SecureConnectEnablement *string `field:"optional" json:"secureConnectEnablement" yaml:"secureConnectEnablement"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#sharing_code | Recipient#sharing_code}.
	SharingCode *string `field:"optional" json:"sharingCode" yaml:"sharingCode"`
	// tokens block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/recipient#tokens | Recipient#tokens}
	Tokens interface{} `field:"optional" json:"tokens" yaml:"tokens"`
}

