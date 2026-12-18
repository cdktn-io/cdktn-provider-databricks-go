// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureengineeringfeature

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/featureengineeringfeature/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference interface {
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
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Delay() *string
	SetDelay(val *string)
	DelayInput() *string
	EffectiveStepDuration() *string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	RefreshCutoffOffset() *string
	StepDuration() *string
	SetStepDuration(val *string)
	StepDurationInput() *string
	StepPolicy() *string
	SetStepPolicy(val *string)
	StepPolicyInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	WindowDuration() *string
	SetWindowDuration(val *string)
	WindowDurationInput() *string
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
	ResetDelay()
	ResetStepDuration()
	ResetStepPolicy()
	ResetWindowDuration()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference
type jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) Delay() *string {
	var returns *string
	_jsii_.Get(
		j,
		"delay",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) DelayInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"delayInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) EffectiveStepDuration() *string {
	var returns *string
	_jsii_.Get(
		j,
		"effectiveStepDuration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) RefreshCutoffOffset() *string {
	var returns *string
	_jsii_.Get(
		j,
		"refreshCutoffOffset",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) StepDuration() *string {
	var returns *string
	_jsii_.Get(
		j,
		"stepDuration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) StepDurationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"stepDurationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) StepPolicy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"stepPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) StepPolicyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"stepPolicyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) WindowDuration() *string {
	var returns *string
	_jsii_.Get(
		j,
		"windowDuration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) WindowDurationInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"windowDurationInput",
		&returns,
	)
	return returns
}


func NewFeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference {
	_init_.Initialize()

	if err := validateNewFeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.featureEngineeringFeature.FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewFeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference_Override(f FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.featureEngineeringFeature.FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		f,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference)SetDelay(val *string) {
	if err := j.validateSetDelayParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"delay",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference)SetStepDuration(val *string) {
	if err := j.validateSetStepDurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"stepDuration",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference)SetStepPolicy(val *string) {
	if err := j.validateSetStepPolicyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"stepPolicy",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference)SetWindowDuration(val *string) {
	if err := j.validateSetWindowDurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"windowDuration",
		val,
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		f,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := f.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		f,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := f.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		f,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := f.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		f,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := f.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		f,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := f.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		f,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := f.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		f,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := f.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		f,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := f.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		f,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := f.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		f,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		f,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := f.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		f,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) ResetDelay() {
	_jsii_.InvokeVoid(
		f,
		"resetDelay",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) ResetStepDuration() {
	_jsii_.InvokeVoid(
		f,
		"resetStepDuration",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) ResetStepPolicy() {
	_jsii_.InvokeVoid(
		f,
		"resetStepPolicy",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) ResetWindowDuration() {
	_jsii_.InvokeVoid(
		f,
		"resetWindowDuration",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := f.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		f,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtoothOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		f,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

