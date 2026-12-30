// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksregisteredmodelversions

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksRegisteredModelVersionsConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/registered_model_versions#full_name | DataDatabricksRegisteredModelVersions#full_name}.
	FullName *string `field:"required" json:"fullName" yaml:"fullName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/registered_model_versions#model_versions | DataDatabricksRegisteredModelVersions#model_versions}.
	ModelVersions interface{} `field:"optional" json:"modelVersions" yaml:"modelVersions"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/registered_model_versions#provider_config | DataDatabricksRegisteredModelVersions#provider_config}.
	ProviderConfig *DataDatabricksRegisteredModelVersionsProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
}

