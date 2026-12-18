// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchdatasources

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/datadatabrickslakewatchdatasources/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference interface {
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
	Csv() DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatCsvOutputReference
	CsvInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormat
	SetInternalValue(val *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormat)
	JsonObject() DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonObjectOutputReference
	JsonObjectInput() interface{}
	JsonString() DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonStringOutputReference
	JsonStringInput() interface{}
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Xml() DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatXmlOutputReference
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
	PutCsv(value *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatCsv)
	PutJsonObject(value *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonObject)
	PutJsonString(value *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonString)
	PutXml(value *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatXml)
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

// The jsii proxy struct for DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference
type jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) Csv() DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatCsvOutputReference {
	var returns DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatCsvOutputReference
	_jsii_.Get(
		j,
		"csv",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) CsvInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"csvInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) InternalValue() *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormat {
	var returns *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormat
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) JsonObject() DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonObjectOutputReference {
	var returns DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonObjectOutputReference
	_jsii_.Get(
		j,
		"jsonObject",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) JsonObjectInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"jsonObjectInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) JsonString() DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonStringOutputReference {
	var returns DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonStringOutputReference
	_jsii_.Get(
		j,
		"jsonString",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) JsonStringInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"jsonStringInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) Xml() DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatXmlOutputReference {
	var returns DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatXmlOutputReference
	_jsii_.Get(
		j,
		"xml",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) XmlInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"xmlInput",
		&returns,
	)
	return returns
}


func NewDataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference {
	_init_.Initialize()

	if err := validateNewDataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksLakewatchDatasources.DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference_Override(d DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksLakewatchDatasources.DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference)SetInternalValue(val *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormat) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) PutCsv(value *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatCsv) {
	if err := d.validatePutCsvParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putCsv",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) PutJsonObject(value *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonObject) {
	if err := d.validatePutJsonObjectParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putJsonObject",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) PutJsonString(value *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatJsonString) {
	if err := d.validatePutJsonStringParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putJsonString",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) PutXml(value *DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatXml) {
	if err := d.validatePutXmlParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putXml",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) ResetCsv() {
	_jsii_.InvokeVoid(
		d,
		"resetCsv",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) ResetJsonObject() {
	_jsii_.InvokeVoid(
		d,
		"resetJsonObject",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) ResetJsonString() {
	_jsii_.InvokeVoid(
		d,
		"resetJsonString",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) ResetXml() {
	_jsii_.InvokeVoid(
		d,
		"resetXml",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DataDatabricksLakewatchDatasourcesDatasourcesAutoloaderEnvelopeCriblInputFormatOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

