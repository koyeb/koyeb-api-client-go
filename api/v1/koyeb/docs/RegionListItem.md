# RegionListItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Coordinates** | Pointer to **[]string** |  | [optional] 
**Status** | Pointer to **string** |  | [optional] 
**Instances** | Pointer to **[]string** |  | [optional] 
**Datacenters** | Pointer to **[]string** |  | [optional] 
**VolumesEnabled** | Pointer to **bool** |  | [optional] 
**Scope** | Pointer to **string** | The scope of the region, continent, metropolitan area, etc. | [optional] 
**ContainerRuntimes** | Pointer to **[]string** | The container runtimes available in this region, in catalog order (the first one is the region default). Only populated when the runtime-choice feature is enabled. | [optional] 

## Methods

### NewRegionListItem

`func NewRegionListItem() *RegionListItem`

NewRegionListItem instantiates a new RegionListItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRegionListItemWithDefaults

`func NewRegionListItemWithDefaults() *RegionListItem`

NewRegionListItemWithDefaults instantiates a new RegionListItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *RegionListItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RegionListItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RegionListItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RegionListItem) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *RegionListItem) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *RegionListItem) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *RegionListItem) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *RegionListItem) HasName() bool`

HasName returns a boolean if a field has been set.

### GetCoordinates

`func (o *RegionListItem) GetCoordinates() []string`

GetCoordinates returns the Coordinates field if non-nil, zero value otherwise.

### GetCoordinatesOk

`func (o *RegionListItem) GetCoordinatesOk() (*[]string, bool)`

GetCoordinatesOk returns a tuple with the Coordinates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoordinates

`func (o *RegionListItem) SetCoordinates(v []string)`

SetCoordinates sets Coordinates field to given value.

### HasCoordinates

`func (o *RegionListItem) HasCoordinates() bool`

HasCoordinates returns a boolean if a field has been set.

### GetStatus

`func (o *RegionListItem) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *RegionListItem) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *RegionListItem) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *RegionListItem) HasStatus() bool`

HasStatus returns a boolean if a field has been set.

### GetInstances

`func (o *RegionListItem) GetInstances() []string`

GetInstances returns the Instances field if non-nil, zero value otherwise.

### GetInstancesOk

`func (o *RegionListItem) GetInstancesOk() (*[]string, bool)`

GetInstancesOk returns a tuple with the Instances field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstances

`func (o *RegionListItem) SetInstances(v []string)`

SetInstances sets Instances field to given value.

### HasInstances

`func (o *RegionListItem) HasInstances() bool`

HasInstances returns a boolean if a field has been set.

### GetDatacenters

`func (o *RegionListItem) GetDatacenters() []string`

GetDatacenters returns the Datacenters field if non-nil, zero value otherwise.

### GetDatacentersOk

`func (o *RegionListItem) GetDatacentersOk() (*[]string, bool)`

GetDatacentersOk returns a tuple with the Datacenters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDatacenters

`func (o *RegionListItem) SetDatacenters(v []string)`

SetDatacenters sets Datacenters field to given value.

### HasDatacenters

`func (o *RegionListItem) HasDatacenters() bool`

HasDatacenters returns a boolean if a field has been set.

### GetVolumesEnabled

`func (o *RegionListItem) GetVolumesEnabled() bool`

GetVolumesEnabled returns the VolumesEnabled field if non-nil, zero value otherwise.

### GetVolumesEnabledOk

`func (o *RegionListItem) GetVolumesEnabledOk() (*bool, bool)`

GetVolumesEnabledOk returns a tuple with the VolumesEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVolumesEnabled

`func (o *RegionListItem) SetVolumesEnabled(v bool)`

SetVolumesEnabled sets VolumesEnabled field to given value.

### HasVolumesEnabled

`func (o *RegionListItem) HasVolumesEnabled() bool`

HasVolumesEnabled returns a boolean if a field has been set.

### GetScope

`func (o *RegionListItem) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *RegionListItem) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *RegionListItem) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *RegionListItem) HasScope() bool`

HasScope returns a boolean if a field has been set.

### GetContainerRuntimes

`func (o *RegionListItem) GetContainerRuntimes() []string`

GetContainerRuntimes returns the ContainerRuntimes field if non-nil, zero value otherwise.

### GetContainerRuntimesOk

`func (o *RegionListItem) GetContainerRuntimesOk() (*[]string, bool)`

GetContainerRuntimesOk returns a tuple with the ContainerRuntimes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContainerRuntimes

`func (o *RegionListItem) SetContainerRuntimes(v []string)`

SetContainerRuntimes sets ContainerRuntimes field to given value.

### HasContainerRuntimes

`func (o *RegionListItem) HasContainerRuntimes() bool`

HasContainerRuntimes returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


