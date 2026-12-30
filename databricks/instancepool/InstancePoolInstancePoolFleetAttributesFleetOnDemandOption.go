// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package instancepool


type InstancePoolInstancePoolFleetAttributesFleetOnDemandOption struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/instance_pool#allocation_strategy | InstancePool#allocation_strategy}.
	AllocationStrategy *string `field:"required" json:"allocationStrategy" yaml:"allocationStrategy"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/instance_pool#instance_pools_to_use_count | InstancePool#instance_pools_to_use_count}.
	InstancePoolsToUseCount *float64 `field:"optional" json:"instancePoolsToUseCount" yaml:"instancePoolsToUseCount"`
}

