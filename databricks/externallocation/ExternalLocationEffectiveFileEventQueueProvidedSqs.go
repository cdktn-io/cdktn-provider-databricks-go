// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package externallocation


type ExternalLocationEffectiveFileEventQueueProvidedSqs struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/external_location#managed_resource_id | ExternalLocation#managed_resource_id}.
	ManagedResourceId *string `field:"optional" json:"managedResourceId" yaml:"managedResourceId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/external_location#queue_url | ExternalLocation#queue_url}.
	QueueUrl *string `field:"optional" json:"queueUrl" yaml:"queueUrl"`
}

