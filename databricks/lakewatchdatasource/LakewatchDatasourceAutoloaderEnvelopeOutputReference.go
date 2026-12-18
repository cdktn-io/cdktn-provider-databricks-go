// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchdatasource

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/lakewatchdatasource/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type LakewatchDatasourceAutoloaderEnvelopeOutputReference interface {
	cdktn.ComplexObject
	CloudWatchLogs() LakewatchDatasourceAutoloaderEnvelopeCloudWatchLogsOutputReference
	CloudWatchLogsInput() interface{}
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
	Cribl() LakewatchDatasourceAutoloaderEnvelopeCriblOutputReference
	CriblInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	JsonArray() LakewatchDatasourceAutoloaderEnvelopeJsonArrayOutputReference
	JsonArrayInput() interface{}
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
	PutCloudWatchLogs(value *LakewatchDatasourceAutoloaderEnvelopeCloudWatchLogs)
	PutCribl(value *LakewatchDatasourceAutoloaderEnvelopeCribl)
	PutJsonArray(value *LakewatchDatasourceAutoloaderEnvelopeJsonArray)
	ResetCloudWatchLogs()
	ResetCribl()
	ResetJsonArray()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for LakewatchDatasourceAutoloaderEnvelopeOutputReference
type jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) CloudWatchLogs() LakewatchDatasourceAutoloaderEnvelopeCloudWatchLogsOutputReference {
	var returns LakewatchDatasourceAutoloaderEnvelopeCloudWatchLogsOutputReference
	_jsii_.Get(
		j,
		"cloudWatchLogs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) CloudWatchLogsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"cloudWatchLogsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) Cribl() LakewatchDatasourceAutoloaderEnvelopeCriblOutputReference {
	var returns LakewatchDatasourceAutoloaderEnvelopeCriblOutputReference
	_jsii_.Get(
		j,
		"cribl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) CriblInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"criblInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) JsonArray() LakewatchDatasourceAutoloaderEnvelopeJsonArrayOutputReference {
	var returns LakewatchDatasourceAutoloaderEnvelopeJsonArrayOutputReference
	_jsii_.Get(
		j,
		"jsonArray",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) JsonArrayInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"jsonArrayInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewLakewatchDatasourceAutoloaderEnvelopeOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) LakewatchDatasourceAutoloaderEnvelopeOutputReference {
	_init_.Initialize()

	if err := validateNewLakewatchDatasourceAutoloaderEnvelopeOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasourceAutoloaderEnvelopeOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewLakewatchDatasourceAutoloaderEnvelopeOutputReference_Override(l LakewatchDatasourceAutoloaderEnvelopeOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasourceAutoloaderEnvelopeOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		l,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		l,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := l.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		l,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := l.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		l,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := l.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		l,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := l.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		l,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := l.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		l,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := l.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		l,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := l.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		l,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := l.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		l,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := l.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		l,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		l,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := l.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		l,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) PutCloudWatchLogs(value *LakewatchDatasourceAutoloaderEnvelopeCloudWatchLogs) {
	if err := l.validatePutCloudWatchLogsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putCloudWatchLogs",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) PutCribl(value *LakewatchDatasourceAutoloaderEnvelopeCribl) {
	if err := l.validatePutCriblParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putCribl",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) PutJsonArray(value *LakewatchDatasourceAutoloaderEnvelopeJsonArray) {
	if err := l.validatePutJsonArrayParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putJsonArray",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) ResetCloudWatchLogs() {
	_jsii_.InvokeVoid(
		l,
		"resetCloudWatchLogs",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) ResetCribl() {
	_jsii_.InvokeVoid(
		l,
		"resetCribl",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) ResetJsonArray() {
	_jsii_.InvokeVoid(
		l,
		"resetJsonArray",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := l.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		l,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		l,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

