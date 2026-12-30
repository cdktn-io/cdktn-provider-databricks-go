// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package query


type QueryParameterTextValue struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/query#value | Query#value}.
	Value *string `field:"required" json:"value" yaml:"value"`
}

