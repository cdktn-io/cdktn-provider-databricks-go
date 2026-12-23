// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package job

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/job/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference interface {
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
	InternalValue() *JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfig
	SetInternalValue(val *JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfig)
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

// The jsii proxy struct for JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference
type jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ArchiveWindowGranularity() *string {
	var returns *string
	_jsii_.Get(
		j,
		"archiveWindowGranularity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ArchiveWindowGranularityInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"archiveWindowGranularityInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ArchiveWindowPeriods() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"archiveWindowPeriods",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ArchiveWindowPeriodsInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"archiveWindowPeriodsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) DetectDataChanges() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"detectDataChanges",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) DetectDataChangesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"detectDataChangesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) InternalValue() *JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfig {
	var returns *JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfig
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) Mode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"mode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) OnlyRefreshCompletePeriods() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"onlyRefreshCompletePeriods",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) OnlyRefreshCompletePeriodsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"onlyRefreshCompletePeriodsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) RefreshWindowGranularity() *string {
	var returns *string
	_jsii_.Get(
		j,
		"refreshWindowGranularity",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) RefreshWindowGranularityInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"refreshWindowGranularityInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) RefreshWindowPeriods() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"refreshWindowPeriods",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) RefreshWindowPeriodsInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"refreshWindowPeriodsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewJobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference {
	_init_.Initialize()

	if err := validateNewJobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.job.JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewJobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference_Override(j JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.job.JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		j,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetArchiveWindowGranularity(val *string) {
	if err := j.validateSetArchiveWindowGranularityParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"archiveWindowGranularity",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetArchiveWindowPeriods(val *float64) {
	if err := j.validateSetArchiveWindowPeriodsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"archiveWindowPeriods",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetDetectDataChanges(val interface{}) {
	if err := j.validateSetDetectDataChangesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"detectDataChanges",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetInternalValue(val *JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfig) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetMode(val *string) {
	if err := j.validateSetModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"mode",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetOnlyRefreshCompletePeriods(val interface{}) {
	if err := j.validateSetOnlyRefreshCompletePeriodsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"onlyRefreshCompletePeriods",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetRefreshWindowGranularity(val *string) {
	if err := j.validateSetRefreshWindowGranularityParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"refreshWindowGranularity",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetRefreshWindowPeriods(val *float64) {
	if err := j.validateSetRefreshWindowPeriodsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"refreshWindowPeriods",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		j,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := j.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		j,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := j.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		j,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := j.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		j,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := j.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		j,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := j.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		j,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := j.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		j,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := j.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		j,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := j.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		j,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := j.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		j,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		j,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := j.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		j,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetArchiveWindowGranularity() {
	_jsii_.InvokeVoid(
		j,
		"resetArchiveWindowGranularity",
		nil, // no parameters
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetArchiveWindowPeriods() {
	_jsii_.InvokeVoid(
		j,
		"resetArchiveWindowPeriods",
		nil, // no parameters
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetDetectDataChanges() {
	_jsii_.InvokeVoid(
		j,
		"resetDetectDataChanges",
		nil, // no parameters
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetMode() {
	_jsii_.InvokeVoid(
		j,
		"resetMode",
		nil, // no parameters
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetOnlyRefreshCompletePeriods() {
	_jsii_.InvokeVoid(
		j,
		"resetOnlyRefreshCompletePeriods",
		nil, // no parameters
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetRefreshWindowGranularity() {
	_jsii_.InvokeVoid(
		j,
		"resetRefreshWindowGranularity",
		nil, // no parameters
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ResetRefreshWindowPeriods() {
	_jsii_.InvokeVoid(
		j,
		"resetRefreshWindowPeriods",
		nil, // no parameters
	)
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := j.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		j,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (j *jsiiProxy_JobTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfigOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		j,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

