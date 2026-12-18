// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchcontentlibraryrules

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/datadatabrickslakewatchcontentlibraryrules/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference interface {
	cdktn.ComplexObject
	Annotations() cdktn.StringMap
	Batch() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateBatchOutputReference
	CatalogName() *string
	Category() *string
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Deduplication() *string
	DeduplicationTimeWindow() *string
	Description() *string
	Fidelity() *string
	// Experimental.
	Fqn() *string
	InternalValue() *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplate
	SetInternalValue(val *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplate)
	Mitre() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateMitreList
	Objective() *string
	Output() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference
	References() *[]*string
	Runbook() *string
	Schedule() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateScheduleOutputReference
	SchemaName() *string
	Streaming() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateStreamingOutputReference
	SuppressUntilTime() *string
	TableParameters() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateTableParametersMap
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Timerange() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateTimerangeOutputReference
	// Experimental.
	ComputeFqn() *string
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	InterpolationAsList() cdktn.IResolvable
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference
type jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Annotations() cdktn.StringMap {
	var returns cdktn.StringMap
	_jsii_.Get(
		j,
		"annotations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Batch() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateBatchOutputReference {
	var returns DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateBatchOutputReference
	_jsii_.Get(
		j,
		"batch",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) CatalogName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"catalogName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Category() *string {
	var returns *string
	_jsii_.Get(
		j,
		"category",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Deduplication() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deduplication",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) DeduplicationTimeWindow() *string {
	var returns *string
	_jsii_.Get(
		j,
		"deduplicationTimeWindow",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Fidelity() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fidelity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) InternalValue() *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplate {
	var returns *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplate
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Mitre() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateMitreList {
	var returns DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateMitreList
	_jsii_.Get(
		j,
		"mitre",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Objective() *string {
	var returns *string
	_jsii_.Get(
		j,
		"objective",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Output() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference {
	var returns DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference
	_jsii_.Get(
		j,
		"output",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) References() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"references",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Runbook() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runbook",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Schedule() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateScheduleOutputReference {
	var returns DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateScheduleOutputReference
	_jsii_.Get(
		j,
		"schedule",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) SchemaName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"schemaName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Streaming() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateStreamingOutputReference {
	var returns DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateStreamingOutputReference
	_jsii_.Get(
		j,
		"streaming",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) SuppressUntilTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"suppressUntilTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) TableParameters() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateTableParametersMap {
	var returns DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateTableParametersMap
	_jsii_.Get(
		j,
		"tableParameters",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Timerange() DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateTimerangeOutputReference {
	var returns DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateTimerangeOutputReference
	_jsii_.Get(
		j,
		"timerange",
		&returns,
	)
	return returns
}


func NewDataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference {
	_init_.Initialize()

	if err := validateNewDataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksLakewatchContentLibraryRules.DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference_Override(d DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksLakewatchContentLibraryRules.DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference)SetInternalValue(val *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplate) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := d.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		d,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

