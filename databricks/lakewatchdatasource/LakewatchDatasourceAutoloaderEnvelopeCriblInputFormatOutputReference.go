// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchdatasource

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/lakewatchdatasource/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference interface {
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
	Csv() LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsvOutputReference
	CsvInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	JsonObject() LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObjectOutputReference
	JsonObjectInput() interface{}
	JsonString() LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonStringOutputReference
	JsonStringInput() interface{}
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Xml() LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXmlOutputReference
	XmlInput() interface{}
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
	PutCsv(value *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsv)
	PutJsonObject(value *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObject)
	PutJsonString(value *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonString)
	PutXml(value *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXml)
	ResetCsv()
	ResetJsonObject()
	ResetJsonString()
	ResetXml()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference
type jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) Csv() LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsvOutputReference {
	var returns LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsvOutputReference
	_jsii_.Get(
		j,
		"csv",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) CsvInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"csvInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) JsonObject() LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObjectOutputReference {
	var returns LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObjectOutputReference
	_jsii_.Get(
		j,
		"jsonObject",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) JsonObjectInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"jsonObjectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) JsonString() LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonStringOutputReference {
	var returns LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonStringOutputReference
	_jsii_.Get(
		j,
		"jsonString",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) JsonStringInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"jsonStringInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) Xml() LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXmlOutputReference {
	var returns LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXmlOutputReference
	_jsii_.Get(
		j,
		"xml",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) XmlInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"xmlInput",
		&returns,
	)
	return returns
}


func NewLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference {
	_init_.Initialize()

	if err := validateNewLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference_Override(l LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.lakewatchDatasource.LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		l,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		l,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		l,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) PutCsv(value *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsv) {
	if err := l.validatePutCsvParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putCsv",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) PutJsonObject(value *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObject) {
	if err := l.validatePutJsonObjectParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putJsonObject",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) PutJsonString(value *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonString) {
	if err := l.validatePutJsonStringParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putJsonString",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) PutXml(value *LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXml) {
	if err := l.validatePutXmlParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		l,
		"putXml",
		[]interface{}{value},
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ResetCsv() {
	_jsii_.InvokeVoid(
		l,
		"resetCsv",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ResetJsonObject() {
	_jsii_.InvokeVoid(
		l,
		"resetJsonObject",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ResetJsonString() {
	_jsii_.InvokeVoid(
		l,
		"resetJsonString",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ResetXml() {
	_jsii_.InvokeVoid(
		l,
		"resetXml",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (l *jsiiProxy_LakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		l,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

