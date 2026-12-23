// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksjob

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/datadatabricksjob/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference interface {
	cdktn.ComplexObject
	ArchiveWindowGranularity() *string
	SetArchiveWindowGranularity(val *string)
	ArchiveWindowGranularityInput() *string
	ArchiveWindowPeriods() *float64
	SetArchiveWindowPeriods(val *float64)
	ArchiveWindowPeriodsInput() *float64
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
	DetectDataChanges() interface{}
	SetDetectDataChanges(val interface{})
	DetectDataChangesInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() *DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfig
	SetInternalValue(val *DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfig)
	Mode() *string
	SetMode(val *string)
	ModeInput() *string
	OnlyRefreshCompletePeriods() interface{}
	SetOnlyRefreshCompletePeriods(val interface{})
	OnlyRefreshCompletePeriodsInput() interface{}
	RefreshWindowGranularity() *string
	SetRefreshWindowGranularity(val *string)
	RefreshWindowGranularityInput() *string
	RefreshWindowPeriods() *float64
	SetRefreshWindowPeriods(val *float64)
	RefreshWindowPeriodsInput() *float64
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
	ResetArchiveWindowGranularity()
	ResetArchiveWindowPeriods()
	ResetDetectDataChanges()
	ResetMode()
	ResetOnlyRefreshCompletePeriods()
	ResetRefreshWindowGranularity()
	ResetRefreshWindowPeriods()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference
type jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ArchiveWindowGranularity() *string {
	var returns *string
	_jsii_.Get(
		j,
		"archiveWindowGranularity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ArchiveWindowGranularityInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"archiveWindowGranularityInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ArchiveWindowPeriods() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"archiveWindowPeriods",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ArchiveWindowPeriodsInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"archiveWindowPeriodsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) DetectDataChanges() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"detectDataChanges",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) DetectDataChangesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"detectDataChangesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) InternalValue() *DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfig {
	var returns *DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfig
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) Mode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"mode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) OnlyRefreshCompletePeriods() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"onlyRefreshCompletePeriods",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) OnlyRefreshCompletePeriodsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"onlyRefreshCompletePeriodsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) RefreshWindowGranularity() *string {
	var returns *string
	_jsii_.Get(
		j,
		"refreshWindowGranularity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) RefreshWindowGranularityInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"refreshWindowGranularityInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) RefreshWindowPeriods() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"refreshWindowPeriods",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) RefreshWindowPeriodsInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"refreshWindowPeriodsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference {
	_init_.Initialize()

	if err := validateNewDataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksJob.DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference_Override(d DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksJob.DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetArchiveWindowGranularity(val *string) {
	if err := j.validateSetArchiveWindowGranularityParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"archiveWindowGranularity",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetArchiveWindowPeriods(val *float64) {
	if err := j.validateSetArchiveWindowPeriodsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"archiveWindowPeriods",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetDetectDataChanges(val interface{}) {
	if err := j.validateSetDetectDataChangesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"detectDataChanges",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetInternalValue(val *DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfig) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetMode(val *string) {
	if err := j.validateSetModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"mode",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetOnlyRefreshCompletePeriods(val interface{}) {
	if err := j.validateSetOnlyRefreshCompletePeriodsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"onlyRefreshCompletePeriods",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetRefreshWindowGranularity(val *string) {
	if err := j.validateSetRefreshWindowGranularityParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"refreshWindowGranularity",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetRefreshWindowPeriods(val *float64) {
	if err := j.validateSetRefreshWindowPeriodsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"refreshWindowPeriods",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetArchiveWindowGranularity() {
	_jsii_.InvokeVoid(
		d,
		"resetArchiveWindowGranularity",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetArchiveWindowPeriods() {
	_jsii_.InvokeVoid(
		d,
		"resetArchiveWindowPeriods",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetDetectDataChanges() {
	_jsii_.InvokeVoid(
		d,
		"resetDetectDataChanges",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetMode() {
	_jsii_.InvokeVoid(
		d,
		"resetMode",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetOnlyRefreshCompletePeriods() {
	_jsii_.InvokeVoid(
		d,
		"resetOnlyRefreshCompletePeriods",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetRefreshWindowGranularity() {
	_jsii_.InvokeVoid(
		d,
		"resetRefreshWindowGranularity",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetRefreshWindowPeriods() {
	_jsii_.InvokeVoid(
		d,
		"resetRefreshWindowPeriods",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DataDatabricksJobJobSettingsSettingsTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

