// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchdatasource

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/datadatabrickslakewatchdatasource/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference interface {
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
	Csv() DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsvOutputReference
	CsvInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormat
	SetInternalValue(val *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormat)
	JsonObject() DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObjectOutputReference
	JsonObjectInput() interface{}
	JsonString() DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonStringOutputReference
	JsonStringInput() interface{}
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Xml() DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXmlOutputReference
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
	PutCsv(value *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsv)
	PutJsonObject(value *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObject)
	PutJsonString(value *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonString)
	PutXml(value *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXml)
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

// The jsii proxy struct for DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference
type jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) Csv() DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsvOutputReference {
	var returns DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsvOutputReference
	_jsii_.Get(
		j,
		"csv",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) CsvInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"csvInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) InternalValue() *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormat {
	var returns *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormat
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) JsonObject() DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObjectOutputReference {
	var returns DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObjectOutputReference
	_jsii_.Get(
		j,
		"jsonObject",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) JsonObjectInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"jsonObjectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) JsonString() DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonStringOutputReference {
	var returns DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonStringOutputReference
	_jsii_.Get(
		j,
		"jsonString",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) JsonStringInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"jsonStringInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) Xml() DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXmlOutputReference {
	var returns DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXmlOutputReference
	_jsii_.Get(
		j,
		"xml",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) XmlInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"xmlInput",
		&returns,
	)
	return returns
}


func NewDataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference {
	_init_.Initialize()

	if err := validateNewDataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksLakewatchDatasource.DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference_Override(d DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksLakewatchDatasource.DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetInternalValue(val *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormat) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) PutCsv(value *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatCsv) {
	if err := d.validatePutCsvParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putCsv",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) PutJsonObject(value *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonObject) {
	if err := d.validatePutJsonObjectParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putJsonObject",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) PutJsonString(value *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatJsonString) {
	if err := d.validatePutJsonStringParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putJsonString",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) PutXml(value *DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatXml) {
	if err := d.validatePutXmlParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putXml",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ResetCsv() {
	_jsii_.InvokeVoid(
		d,
		"resetCsv",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ResetJsonObject() {
	_jsii_.InvokeVoid(
		d,
		"resetJsonObject",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ResetJsonString() {
	_jsii_.InvokeVoid(
		d,
		"resetJsonString",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ResetXml() {
	_jsii_.InvokeVoid(
		d,
		"resetXml",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourceAutoloaderEnvelopeCriblInputFormatOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

