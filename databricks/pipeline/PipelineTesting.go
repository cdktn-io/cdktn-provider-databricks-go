// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package pipeline


type PipelineTesting struct {
	// environment block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#environment | Pipeline#environment}
	Environment *PipelineTestingEnvironment `field:"optional" json:"environment" yaml:"environment"`
	// sources block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/pipeline#sources | Pipeline#sources}
	Sources interface{} `field:"optional" json:"sources" yaml:"sources"`
}

