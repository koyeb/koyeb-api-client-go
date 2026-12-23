# CreateService

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AppId** | Pointer to **string** |  | [optional] 
**Definition** | Pointer to [**DeploymentDefinition**](DeploymentDefinition.md) |  | [optional] 
**LifeCycle** | Pointer to [**ServiceLifeCycle**](ServiceLifeCycle.md) |  | [optional] 
**InstanceSnapshotId** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**ServiceAccountId** | Pointer to **string** | (Optional) The Albe service account ID to associate with the service. Immutable after creation. | [optional] 
**ProvisioningOnlyServiceAccount** | Pointer to **bool** | (Optional) When true, the service account token is mounted only in the init container that fetches secrets at startup; the app and build containers don&#39;t get it. Requires service_account_id. Can&#39;t be changed after creation. | [optional] 

## Methods

### NewCreateService

`func NewCreateService() *CreateService`

NewCreateService instantiates a new CreateService object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateServiceWithDefaults

`func NewCreateServiceWithDefaults() *CreateService`

NewCreateServiceWithDefaults instantiates a new CreateService object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAppId

`func (o *CreateService) GetAppId() string`

GetAppId returns the AppId field if non-nil, zero value otherwise.

### GetAppIdOk

`func (o *CreateService) GetAppIdOk() (*string, bool)`

GetAppIdOk returns a tuple with the AppId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppId

`func (o *CreateService) SetAppId(v string)`

SetAppId sets AppId field to given value.

### HasAppId

`func (o *CreateService) HasAppId() bool`

HasAppId returns a boolean if a field has been set.

### GetDefinition

`func (o *CreateService) GetDefinition() DeploymentDefinition`

GetDefinition returns the Definition field if non-nil, zero value otherwise.

### GetDefinitionOk

`func (o *CreateService) GetDefinitionOk() (*DeploymentDefinition, bool)`

GetDefinitionOk returns a tuple with the Definition field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefinition

`func (o *CreateService) SetDefinition(v DeploymentDefinition)`

SetDefinition sets Definition field to given value.

### HasDefinition

`func (o *CreateService) HasDefinition() bool`

HasDefinition returns a boolean if a field has been set.

### GetLifeCycle

`func (o *CreateService) GetLifeCycle() ServiceLifeCycle`

GetLifeCycle returns the LifeCycle field if non-nil, zero value otherwise.

### GetLifeCycleOk

`func (o *CreateService) GetLifeCycleOk() (*ServiceLifeCycle, bool)`

GetLifeCycleOk returns a tuple with the LifeCycle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLifeCycle

`func (o *CreateService) SetLifeCycle(v ServiceLifeCycle)`

SetLifeCycle sets LifeCycle field to given value.

### HasLifeCycle

`func (o *CreateService) HasLifeCycle() bool`

HasLifeCycle returns a boolean if a field has been set.

### GetInstanceSnapshotId

`func (o *CreateService) GetInstanceSnapshotId() string`

GetInstanceSnapshotId returns the InstanceSnapshotId field if non-nil, zero value otherwise.

### GetInstanceSnapshotIdOk

`func (o *CreateService) GetInstanceSnapshotIdOk() (*string, bool)`

GetInstanceSnapshotIdOk returns a tuple with the InstanceSnapshotId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstanceSnapshotId

`func (o *CreateService) SetInstanceSnapshotId(v string)`

SetInstanceSnapshotId sets InstanceSnapshotId field to given value.

### HasInstanceSnapshotId

`func (o *CreateService) HasInstanceSnapshotId() bool`

HasInstanceSnapshotId returns a boolean if a field has been set.

### GetName

`func (o *CreateService) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CreateService) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CreateService) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *CreateService) HasName() bool`

HasName returns a boolean if a field has been set.

### GetServiceAccountId

`func (o *CreateService) GetServiceAccountId() string`

GetServiceAccountId returns the ServiceAccountId field if non-nil, zero value otherwise.

### GetServiceAccountIdOk

`func (o *CreateService) GetServiceAccountIdOk() (*string, bool)`

GetServiceAccountIdOk returns a tuple with the ServiceAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceAccountId

`func (o *CreateService) SetServiceAccountId(v string)`

SetServiceAccountId sets ServiceAccountId field to given value.

### HasServiceAccountId

`func (o *CreateService) HasServiceAccountId() bool`

HasServiceAccountId returns a boolean if a field has been set.

### GetProvisioningOnlyServiceAccount

`func (o *CreateService) GetProvisioningOnlyServiceAccount() bool`

GetProvisioningOnlyServiceAccount returns the ProvisioningOnlyServiceAccount field if non-nil, zero value otherwise.

### GetProvisioningOnlyServiceAccountOk

`func (o *CreateService) GetProvisioningOnlyServiceAccountOk() (*bool, bool)`

GetProvisioningOnlyServiceAccountOk returns a tuple with the ProvisioningOnlyServiceAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProvisioningOnlyServiceAccount

`func (o *CreateService) SetProvisioningOnlyServiceAccount(v bool)`

SetProvisioningOnlyServiceAccount sets ProvisioningOnlyServiceAccount field to given value.

### HasProvisioningOnlyServiceAccount

`func (o *CreateService) HasProvisioningOnlyServiceAccount() bool`

HasProvisioningOnlyServiceAccount returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


