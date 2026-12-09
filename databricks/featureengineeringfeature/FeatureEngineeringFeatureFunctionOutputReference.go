// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureengineeringfeature

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/featureengineeringfeature/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type FeatureEngineeringFeatureFunctionOutputReference interface {
	cdktn.ComplexObject
	AggregationFunction() FeatureEngineeringFeatureFunctionAggregationFunctionOutputReference
	AggregationFunctionInput() interface{}
	ColumnSelection() FeatureEngineeringFeatureFunctionColumnSelectionOutputReference
	ColumnSelectionInput() interface{}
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
	CustomUdf() FeatureEngineeringFeatureFunctionCustomUdfOutputReference
	CustomUdfInput() interface{}
	ExtraParameters() FeatureEngineeringFeatureFunctionExtraParametersList
	ExtraParametersInput() interface{}
	// Experimental.
	Fqn() *string
	FunctionType() *string
	SetFunctionType(val *string)
	FunctionTypeInput() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	Lookup() FeatureEngineeringFeatureFunctionLookupOutputReference
	LookupInput() interface{}
	SecondaryKeys() FeatureEngineeringFeatureFunctionSecondaryKeysOutputReference
	SecondaryKeysInput() interface{}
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
	PutAggregationFunction(value *FeatureEngineeringFeatureFunctionAggregationFunction)
	PutColumnSelection(value *FeatureEngineeringFeatureFunctionColumnSelection)
	PutCustomUdf(value *FeatureEngineeringFeatureFunctionCustomUdf)
	PutExtraParameters(value interface{})
	PutLookup(value *FeatureEngineeringFeatureFunctionLookup)
	PutSecondaryKeys(value *FeatureEngineeringFeatureFunctionSecondaryKeys)
	ResetAggregationFunction()
	ResetColumnSelection()
	ResetCustomUdf()
	ResetExtraParameters()
	ResetFunctionType()
	ResetLookup()
	ResetSecondaryKeys()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for FeatureEngineeringFeatureFunctionOutputReference
type jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) AggregationFunction() FeatureEngineeringFeatureFunctionAggregationFunctionOutputReference {
	var returns FeatureEngineeringFeatureFunctionAggregationFunctionOutputReference
	_jsii_.Get(
		j,
		"aggregationFunction",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) AggregationFunctionInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"aggregationFunctionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ColumnSelection() FeatureEngineeringFeatureFunctionColumnSelectionOutputReference {
	var returns FeatureEngineeringFeatureFunctionColumnSelectionOutputReference
	_jsii_.Get(
		j,
		"columnSelection",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ColumnSelectionInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"columnSelectionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) CustomUdf() FeatureEngineeringFeatureFunctionCustomUdfOutputReference {
	var returns FeatureEngineeringFeatureFunctionCustomUdfOutputReference
	_jsii_.Get(
		j,
		"customUdf",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) CustomUdfInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"customUdfInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ExtraParameters() FeatureEngineeringFeatureFunctionExtraParametersList {
	var returns FeatureEngineeringFeatureFunctionExtraParametersList
	_jsii_.Get(
		j,
		"extraParameters",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ExtraParametersInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"extraParametersInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) FunctionType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"functionType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) FunctionTypeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"functionTypeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) Lookup() FeatureEngineeringFeatureFunctionLookupOutputReference {
	var returns FeatureEngineeringFeatureFunctionLookupOutputReference
	_jsii_.Get(
		j,
		"lookup",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) LookupInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"lookupInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) SecondaryKeys() FeatureEngineeringFeatureFunctionSecondaryKeysOutputReference {
	var returns FeatureEngineeringFeatureFunctionSecondaryKeysOutputReference
	_jsii_.Get(
		j,
		"secondaryKeys",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) SecondaryKeysInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"secondaryKeysInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewFeatureEngineeringFeatureFunctionOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) FeatureEngineeringFeatureFunctionOutputReference {
	_init_.Initialize()

	if err := validateNewFeatureEngineeringFeatureFunctionOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.featureEngineeringFeature.FeatureEngineeringFeatureFunctionOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewFeatureEngineeringFeatureFunctionOutputReference_Override(f FeatureEngineeringFeatureFunctionOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.featureEngineeringFeature.FeatureEngineeringFeatureFunctionOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		f,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference)SetFunctionType(val *string) {
	if err := j.validateSetFunctionTypeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"functionType",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		f,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		f,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) PutAggregationFunction(value *FeatureEngineeringFeatureFunctionAggregationFunction) {
	if err := f.validatePutAggregationFunctionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		f,
		"putAggregationFunction",
		[]interface{}{value},
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) PutColumnSelection(value *FeatureEngineeringFeatureFunctionColumnSelection) {
	if err := f.validatePutColumnSelectionParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		f,
		"putColumnSelection",
		[]interface{}{value},
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) PutCustomUdf(value *FeatureEngineeringFeatureFunctionCustomUdf) {
	if err := f.validatePutCustomUdfParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		f,
		"putCustomUdf",
		[]interface{}{value},
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) PutExtraParameters(value interface{}) {
	if err := f.validatePutExtraParametersParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		f,
		"putExtraParameters",
		[]interface{}{value},
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) PutLookup(value *FeatureEngineeringFeatureFunctionLookup) {
	if err := f.validatePutLookupParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		f,
		"putLookup",
		[]interface{}{value},
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) PutSecondaryKeys(value *FeatureEngineeringFeatureFunctionSecondaryKeys) {
	if err := f.validatePutSecondaryKeysParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		f,
		"putSecondaryKeys",
		[]interface{}{value},
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ResetAggregationFunction() {
	_jsii_.InvokeVoid(
		f,
		"resetAggregationFunction",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ResetColumnSelection() {
	_jsii_.InvokeVoid(
		f,
		"resetColumnSelection",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ResetCustomUdf() {
	_jsii_.InvokeVoid(
		f,
		"resetCustomUdf",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ResetExtraParameters() {
	_jsii_.InvokeVoid(
		f,
		"resetExtraParameters",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ResetFunctionType() {
	_jsii_.InvokeVoid(
		f,
		"resetFunctionType",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ResetLookup() {
	_jsii_.InvokeVoid(
		f,
		"resetLookup",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ResetSecondaryKeys() {
	_jsii_.InvokeVoid(
		f,
		"resetSecondaryKeys",
		nil, // no parameters
	)
}

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (f *jsiiProxy_FeatureEngineeringFeatureFunctionOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		f,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

