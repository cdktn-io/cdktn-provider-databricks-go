// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeature


type DataDatabricksFeatureEngineeringFeatureSourceRequestSource struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#dataframe_schema | DataDatabricksFeatureEngineeringFeature#dataframe_schema}.
	DataframeSchema *string `field:"optional" json:"dataframeSchema" yaml:"dataframeSchema"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#flat_schema | DataDatabricksFeatureEngineeringFeature#flat_schema}.
	FlatSchema *DataDatabricksFeatureEngineeringFeatureSourceRequestSourceFlatSchema `field:"optional" json:"flatSchema" yaml:"flatSchema"`
}

