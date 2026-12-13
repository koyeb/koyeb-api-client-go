/*
Koyeb Rest API

Welcome to the Koyeb API documentation.  The Koyeb API allows you to interact with the Koyeb platform in a simple, programmatic way using conventional HTTP requests. The API has predictable resource-oriented URLs, allowing you to request, retrieve and execute actions on resources efficiently.  The API returns JSON-encoded responses and uses standard HTTP response codes, and verbs.  All of the functionality available in the Koyeb Control Panel is also available via the API, allowing you to automate repetitive and complex actions as required.  All production API requests are made to:  - https://app.koyeb.com/<version>  All data is sent and received as JSON.  ## Constructing Requests  Requests are made of three components:  - Base URL: `https://app.koyeb.com` - API Version: `v1` - Resource path: `apps`  To construct a proper request, you need to format the URL as follows:  `https://app.koyeb.com/{version}/{resource}`  Example: `https://app.koyeb.com/v1/apps`  The following code is an example request to retrieve the list of Apps.  ``` $ curl -H 'Authorization: Bearer 1111-1111-1111-1111-1111' https://app.koyeb.com/v1/apps {   \"apps\": [     {       \"id\": \"e267e09d-a2ef-4672-95c7-bf88d787a274\",       \"name\": \"demo\",       \"organization_id\": \"c402bcad-d06d-4fd6-8af2-08b790c0e249\",       \"updated_at\": \"2021-04-26T08:28:59.221274Z\",       \"created_at\": \"2021-04-26T08:28:59.221274Z\",       \"domains\": [         {           \"name\": \"demo-koyeb.koyeb.app\",           \"deployment_group\": \"prod\"         }       ]     },     {       \"id\": \"e38caea5-5acb-4fec-aa65-81749546b470\",       \"name\": \"www\",       \"organization_id\": \"c402bcad-d06d-4fd6-8af2-08b790c0e249\",       \"updated_at\": \"2021-05-04T08:56:40.557792Z\",       \"created_at\": \"2021-05-04T08:56:40.557792Z\",       \"domains\": [         {           \"name\": \"www-koyeb.koyeb.app\",           \"deployment_group\": \"prod\"         }       ]     }   ],   \"limit\": 20,   \"offset\": 0,   \"count\": 2 } ```  # Authentication  The Koyeb API uses API keys to authenticate requests. You can view and manage your API keys in the Koyeb Control Panel.  Your API keys carry many privileges. Take care to keep them secure! Do not share your secret API keys in publicly accessible areas such as GitHub, Slack, client-side code, and so forth.  To make an authenticated request, include a bearer-type Authorization header containing your API key, prefixed with `Bearer `:  ``` Authorization: Bearer <your-api-key> ```  All API requests must be made over HTTPS. Calls made over plain HTTP will fail. API requests without authentication will also fail.  # Errors  We use conventional HTTP response codes to indicate the success or failure of an API request.  In general, codes in the 2xx range indicate success, codes in the 4xx range indicate an error that resulted from the provided information (e.g., a required parameter is missing, resource not found), and codes in the 5xx range indicate an error with our servers.  ## HTTP Status Code Summary  - `200 OK` - Everything worked as expected. - `400 Bad Request` - Often missing a required parameter. - `401 Unauthorized` - No valid API key provided. - `402 Request Failed` - Parameters were valid, but the request failed. - `403 Forbidden` - Insufficient privileges to access the requested resource. - `404 Not Found` - The requested item doesn't exist. - `50x` Server errors - Something went wrong on the API domain's end.  Input and output data must be valid JSON with the appropriate Content-Type header set.  ## Attributes  - code:    - `invalid_argument`: Occur when your request has invalid parameters.   - `unknown_resource`: Occur when the resource doesn't exist.   - `authentication_error`: Arise when there is a problem with authentication.   - `rate_limit_error`: Too many requests hit the API too quickly.   - `authorization_required`: You don't have sufficient right to access the resource.   - `api_error`: API errors use in case of a problem with api domain's servers (extremely uncommon).  - message:    - A human-readable error giving more details about the error  - status:    - The HTTP code returned by the server.  - fields (Optional):    - An array of parameters with a human-readable message giving more details about the error.  ## Errors responses example  Response 400 (application/json)  ``` {   \"status\": 400,   \"code\": \"invalid_argument\",   \"message\": \"Invalid argument\",   \"fields\": [     {       \"field\": \"definition.docker.image\",       \"description\": \"cannot be blank\"     }   ] } ```  Response 401 (application/json)  ``` {   \"status\": 401,   \"code\": \"authentication_error\",   \"message\": \"Request unauthenticated with bearer\" } ```  Response 403 (application/json)  ``` {   \"status\": 403,   \"code\": \"authentication_required\",   \"message\": \"You don't have the requested permission to access to resource.\" } ```   Response 404 (application/json)  ``` {   \"status\": 404,   \"code\": \"unknown_resource\",   \"message\": \"App not found\" } ```  # Pagination  All top-level API resources receive a paginated response. For instance, list Apps, list Services, and others share a standard structure, taking two parameters: limit and offset.  **Paginated request**  Requests against paginated endpoints accept two query string arguments:  * *limit*, a positive integer lower or equal to 100 to select the number of items to display. * *offset*, an integer to indicate the position to start at.  Paginated endpoints usually also accept filters to search and sort results. These filters are documented along with each endpoint documentation. 

API version: 1.0.0
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package koyeb

import (
	"encoding/json"
)

// RegionListItem struct for RegionListItem
type RegionListItem struct {
	Id *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
	Coordinates []string `json:"coordinates,omitempty"`
	Status *string `json:"status,omitempty"`
	Instances []string `json:"instances,omitempty"`
	Datacenters []string `json:"datacenters,omitempty"`
	VolumesEnabled *bool `json:"volumes_enabled,omitempty"`
	// The scope of the region, continent, metropolitan area, etc.
	Scope *string `json:"scope,omitempty"`
	// The container runtimes available in this region, in catalog order (the first one is the region default). Only populated when the runtime-choice feature is enabled.
	ContainerRuntimes []string `json:"container_runtimes,omitempty"`
}

// NewRegionListItem instantiates a new RegionListItem object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewRegionListItem() *RegionListItem {
	this := RegionListItem{}
	return &this
}

// NewRegionListItemWithDefaults instantiates a new RegionListItem object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewRegionListItemWithDefaults() *RegionListItem {
	this := RegionListItem{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *RegionListItem) GetId() string {
	if o == nil || isNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegionListItem) GetIdOk() (*string, bool) {
	if o == nil || isNil(o.Id) {
    return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *RegionListItem) HasId() bool {
	if o != nil && !isNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *RegionListItem) SetId(v string) {
	o.Id = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *RegionListItem) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegionListItem) GetNameOk() (*string, bool) {
	if o == nil || isNil(o.Name) {
    return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *RegionListItem) HasName() bool {
	if o != nil && !isNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *RegionListItem) SetName(v string) {
	o.Name = &v
}

// GetCoordinates returns the Coordinates field value if set, zero value otherwise.
func (o *RegionListItem) GetCoordinates() []string {
	if o == nil || isNil(o.Coordinates) {
		var ret []string
		return ret
	}
	return o.Coordinates
}

// GetCoordinatesOk returns a tuple with the Coordinates field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegionListItem) GetCoordinatesOk() ([]string, bool) {
	if o == nil || isNil(o.Coordinates) {
    return nil, false
	}
	return o.Coordinates, true
}

// HasCoordinates returns a boolean if a field has been set.
func (o *RegionListItem) HasCoordinates() bool {
	if o != nil && !isNil(o.Coordinates) {
		return true
	}

	return false
}

// SetCoordinates gets a reference to the given []string and assigns it to the Coordinates field.
func (o *RegionListItem) SetCoordinates(v []string) {
	o.Coordinates = v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *RegionListItem) GetStatus() string {
	if o == nil || isNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegionListItem) GetStatusOk() (*string, bool) {
	if o == nil || isNil(o.Status) {
    return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *RegionListItem) HasStatus() bool {
	if o != nil && !isNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *RegionListItem) SetStatus(v string) {
	o.Status = &v
}

// GetInstances returns the Instances field value if set, zero value otherwise.
func (o *RegionListItem) GetInstances() []string {
	if o == nil || isNil(o.Instances) {
		var ret []string
		return ret
	}
	return o.Instances
}

// GetInstancesOk returns a tuple with the Instances field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegionListItem) GetInstancesOk() ([]string, bool) {
	if o == nil || isNil(o.Instances) {
    return nil, false
	}
	return o.Instances, true
}

// HasInstances returns a boolean if a field has been set.
func (o *RegionListItem) HasInstances() bool {
	if o != nil && !isNil(o.Instances) {
		return true
	}

	return false
}

// SetInstances gets a reference to the given []string and assigns it to the Instances field.
func (o *RegionListItem) SetInstances(v []string) {
	o.Instances = v
}

// GetDatacenters returns the Datacenters field value if set, zero value otherwise.
func (o *RegionListItem) GetDatacenters() []string {
	if o == nil || isNil(o.Datacenters) {
		var ret []string
		return ret
	}
	return o.Datacenters
}

// GetDatacentersOk returns a tuple with the Datacenters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegionListItem) GetDatacentersOk() ([]string, bool) {
	if o == nil || isNil(o.Datacenters) {
    return nil, false
	}
	return o.Datacenters, true
}

// HasDatacenters returns a boolean if a field has been set.
func (o *RegionListItem) HasDatacenters() bool {
	if o != nil && !isNil(o.Datacenters) {
		return true
	}

	return false
}

// SetDatacenters gets a reference to the given []string and assigns it to the Datacenters field.
func (o *RegionListItem) SetDatacenters(v []string) {
	o.Datacenters = v
}

// GetVolumesEnabled returns the VolumesEnabled field value if set, zero value otherwise.
func (o *RegionListItem) GetVolumesEnabled() bool {
	if o == nil || isNil(o.VolumesEnabled) {
		var ret bool
		return ret
	}
	return *o.VolumesEnabled
}

// GetVolumesEnabledOk returns a tuple with the VolumesEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegionListItem) GetVolumesEnabledOk() (*bool, bool) {
	if o == nil || isNil(o.VolumesEnabled) {
    return nil, false
	}
	return o.VolumesEnabled, true
}

// HasVolumesEnabled returns a boolean if a field has been set.
func (o *RegionListItem) HasVolumesEnabled() bool {
	if o != nil && !isNil(o.VolumesEnabled) {
		return true
	}

	return false
}

// SetVolumesEnabled gets a reference to the given bool and assigns it to the VolumesEnabled field.
func (o *RegionListItem) SetVolumesEnabled(v bool) {
	o.VolumesEnabled = &v
}

// GetScope returns the Scope field value if set, zero value otherwise.
func (o *RegionListItem) GetScope() string {
	if o == nil || isNil(o.Scope) {
		var ret string
		return ret
	}
	return *o.Scope
}

// GetScopeOk returns a tuple with the Scope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegionListItem) GetScopeOk() (*string, bool) {
	if o == nil || isNil(o.Scope) {
    return nil, false
	}
	return o.Scope, true
}

// HasScope returns a boolean if a field has been set.
func (o *RegionListItem) HasScope() bool {
	if o != nil && !isNil(o.Scope) {
		return true
	}

	return false
}

// SetScope gets a reference to the given string and assigns it to the Scope field.
func (o *RegionListItem) SetScope(v string) {
	o.Scope = &v
}

// GetContainerRuntimes returns the ContainerRuntimes field value if set, zero value otherwise.
func (o *RegionListItem) GetContainerRuntimes() []string {
	if o == nil || isNil(o.ContainerRuntimes) {
		var ret []string
		return ret
	}
	return o.ContainerRuntimes
}

// GetContainerRuntimesOk returns a tuple with the ContainerRuntimes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RegionListItem) GetContainerRuntimesOk() ([]string, bool) {
	if o == nil || isNil(o.ContainerRuntimes) {
    return nil, false
	}
	return o.ContainerRuntimes, true
}

// HasContainerRuntimes returns a boolean if a field has been set.
func (o *RegionListItem) HasContainerRuntimes() bool {
	if o != nil && !isNil(o.ContainerRuntimes) {
		return true
	}

	return false
}

// SetContainerRuntimes gets a reference to the given []string and assigns it to the ContainerRuntimes field.
func (o *RegionListItem) SetContainerRuntimes(v []string) {
	o.ContainerRuntimes = v
}

func (o RegionListItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.Coordinates) {
		toSerialize["coordinates"] = o.Coordinates
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.Instances) {
		toSerialize["instances"] = o.Instances
	}
	if !isNil(o.Datacenters) {
		toSerialize["datacenters"] = o.Datacenters
	}
	if !isNil(o.VolumesEnabled) {
		toSerialize["volumes_enabled"] = o.VolumesEnabled
	}
	if !isNil(o.Scope) {
		toSerialize["scope"] = o.Scope
	}
	if !isNil(o.ContainerRuntimes) {
		toSerialize["container_runtimes"] = o.ContainerRuntimes
	}
	return json.Marshal(toSerialize)
}

type NullableRegionListItem struct {
	value *RegionListItem
	isSet bool
}

func (v NullableRegionListItem) Get() *RegionListItem {
	return v.value
}

func (v *NullableRegionListItem) Set(val *RegionListItem) {
	v.value = val
	v.isSet = true
}

func (v NullableRegionListItem) IsSet() bool {
	return v.isSet
}

func (v *NullableRegionListItem) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableRegionListItem(val *RegionListItem) *NullableRegionListItem {
	return &NullableRegionListItem{value: val, isSet: true}
}

func (v NullableRegionListItem) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableRegionListItem) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


