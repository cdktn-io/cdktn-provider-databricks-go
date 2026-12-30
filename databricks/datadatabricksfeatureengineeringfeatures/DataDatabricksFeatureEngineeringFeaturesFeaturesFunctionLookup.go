// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeatures


type DataDatabricksFeatureEngineeringFeaturesFeaturesFunctionLookup struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#entities | DataDatabricksFeatureEngineeringFeatures#entities}.
	Entities interface{} `field:"required" json:"entities" yaml:"entities"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#feature | DataDatabricksFeatureEngineeringFeatures#feature}.
	Feature *DataDatabricksFeatureEngineeringFeaturesFeaturesFunctionLookupFeature `field:"required" json:"feature" yaml:"feature"`
}

