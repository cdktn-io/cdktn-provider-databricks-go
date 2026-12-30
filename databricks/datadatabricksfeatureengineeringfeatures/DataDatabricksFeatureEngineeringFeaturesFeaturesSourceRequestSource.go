// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeatures


type DataDatabricksFeatureEngineeringFeaturesFeaturesSourceRequestSource struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#dataframe_schema | DataDatabricksFeatureEngineeringFeatures#dataframe_schema}.
	DataframeSchema *string `field:"optional" json:"dataframeSchema" yaml:"dataframeSchema"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#flat_schema | DataDatabricksFeatureEngineeringFeatures#flat_schema}.
	FlatSchema *DataDatabricksFeatureEngineeringFeaturesFeaturesSourceRequestSourceFlatSchema `field:"optional" json:"flatSchema" yaml:"flatSchema"`
}

