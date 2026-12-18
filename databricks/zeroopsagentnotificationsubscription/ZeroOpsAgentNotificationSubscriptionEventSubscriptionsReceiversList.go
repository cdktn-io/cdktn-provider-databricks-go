// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package zeroopsagentnotificationsubscription

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/zeroopsagentnotificationsubscription/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList interface {
	cdktn.ComplexList
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	// Experimental.
	WrapsSet() *bool
	// Experimental.
	SetWrapsSet(val *bool)
	// Creating an iterator for this complex list.
	//
	// The list will be converted into a map with the mapKeyAttributeName as the key.
	// Experimental.
	AllWithMapKey(mapKeyAttributeName *string) cdktn.DynamicListTerraformIterator
	// Experimental.
	ComputeFqn() *string
	Get(index *float64) ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversOutputReference
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList
type jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList struct {
	internal.Type__cdktnComplexList
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) WrapsSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"wrapsSet",
		&returns,
	)
	return returns
}


func NewZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList {
	_init_.Initialize()

	if err := validateNewZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversListParameters(terraformResource, terraformAttribute, wrapsSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList{}

	_jsii_.Create(
		"@cdktn/provider-databricks.zeroOpsAgentNotificationSubscription.ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList",
		[]interface{}{terraformResource, terraformAttribute, wrapsSet},
		&j,
	)

	return &j
}

func NewZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList_Override(z ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.zeroOpsAgentNotificationSubscription.ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList",
		[]interface{}{terraformResource, terraformAttribute, wrapsSet},
		z,
	)
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList)SetWrapsSet(val *bool) {
	if err := j.validateSetWrapsSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"wrapsSet",
		val,
	)
}

func (z *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) AllWithMapKey(mapKeyAttributeName *string) cdktn.DynamicListTerraformIterator {
	if err := z.validateAllWithMapKeyParameters(mapKeyAttributeName); err != nil {
		panic(err)
	}
	var returns cdktn.DynamicListTerraformIterator

	_jsii_.Invoke(
		z,
		"allWithMapKey",
		[]interface{}{mapKeyAttributeName},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		z,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) Get(index *float64) ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversOutputReference {
	if err := z.validateGetParameters(index); err != nil {
		panic(err)
	}
	var returns ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversOutputReference

	_jsii_.Invoke(
		z,
		"get",
		[]interface{}{index},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) Resolve(context cdktn.IResolveContext) interface{} {
	if err := z.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		z,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentNotificationSubscriptionEventSubscriptionsReceiversList) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		z,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

