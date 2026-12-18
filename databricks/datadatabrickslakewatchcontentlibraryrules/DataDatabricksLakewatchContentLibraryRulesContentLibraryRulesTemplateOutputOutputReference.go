// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchcontentlibraryrules

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/datadatabrickslakewatchcontentlibraryrules/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference interface {
	cdktn.ComplexObject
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
	Context() *map[string]*string
	SetContext(val *map[string]*string)
	ContextInput() *map[string]*string
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	DefaultContext() interface{}
	SetDefaultContext(val interface{})
	DefaultContextInput() interface{}
	EventTimeColumn() *string
	SetEventTimeColumn(val *string)
	EventTimeColumnInput() *string
	// Experimental.
	Fqn() *string
	InternalValue() *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutput
	SetInternalValue(val *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutput)
	Summary() *string
	SetSummary(val *string)
	SummaryInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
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
	ResetContext()
	ResetDefaultContext()
	ResetEventTimeColumn()
	ResetSummary()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference
type jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) Context() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"context",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) ContextInput() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"contextInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) DefaultContext() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"defaultContext",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) DefaultContextInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"defaultContextInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) EventTimeColumn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"eventTimeColumn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) EventTimeColumnInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"eventTimeColumnInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) InternalValue() *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutput {
	var returns *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutput
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) Summary() *string {
	var returns *string
	_jsii_.Get(
		j,
		"summary",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) SummaryInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"summaryInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference {
	_init_.Initialize()

	if err := validateNewDataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksLakewatchContentLibraryRules.DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference_Override(d DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksLakewatchContentLibraryRules.DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference)SetContext(val *map[string]*string) {
	if err := j.validateSetContextParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"context",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference)SetDefaultContext(val interface{}) {
	if err := j.validateSetDefaultContextParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"defaultContext",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference)SetEventTimeColumn(val *string) {
	if err := j.validateSetEventTimeColumnParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"eventTimeColumn",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference)SetInternalValue(val *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutput) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference)SetSummary(val *string) {
	if err := j.validateSetSummaryParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"summary",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) ResetContext() {
	_jsii_.InvokeVoid(
		d,
		"resetContext",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) ResetDefaultContext() {
	_jsii_.InvokeVoid(
		d,
		"resetDefaultContext",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) ResetEventTimeColumn() {
	_jsii_.InvokeVoid(
		d,
		"resetEventTimeColumn",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) ResetSummary() {
	_jsii_.InvokeVoid(
		d,
		"resetSummary",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutputOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

