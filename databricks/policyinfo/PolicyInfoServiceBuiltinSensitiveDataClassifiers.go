// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policyinfo


type PolicyInfoServiceBuiltinSensitiveDataClassifiers struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#classifier_name | PolicyInfo#classifier_name}.
	ClassifierName *string `field:"required" json:"classifierName" yaml:"classifierName"`
}

