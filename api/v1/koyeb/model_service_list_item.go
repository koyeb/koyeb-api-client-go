/*
Koyeb Rest API

Welcome to the Koyeb API documentation.  The Koyeb API allows you to interact with the Koyeb platform in a simple, programmatic way using conventional HTTP requests. The API has predictable resource-oriented URLs, allowing you to request, retrieve and execute actions on resources efficiently.  The API returns JSON-encoded responses and uses standard HTTP response codes, and verbs.  All of the functionality available in the Koyeb Control Panel is also available via the API, allowing you to automate repetitive and complex actions as required.  All production API requests are made to:  - https://app.koyeb.com/<version>  All data is sent and received as JSON.  ## Constructing Requests  Requests are made of three components:  - Base URL: `https://app.koyeb.com` - API Version: `v1` - Resource path: `apps`  To construct a proper request, you need to format the URL as follows:  `https://app.koyeb.com/{version}/{resource}`  Example: `https://app.koyeb.com/v1/apps`  The following code is an example request to retrieve the list of Apps.  ``` $ curl -H 'Authorization: Bearer 1111-1111-1111-1111-1111' https://app.koyeb.com/v1/apps {   \"apps\": [     {       \"id\": \"e267e09d-a2ef-4672-95c7-bf88d787a274\",       \"name\": \"demo\",       \"organization_id\": \"c402bcad-d06d-4fd6-8af2-08b790c0e249\",       \"updated_at\": \"2021-04-26T08:28:59.221274Z\",       \"created_at\": \"2021-04-26T08:28:59.221274Z\",       \"domains\": [         {           \"name\": \"demo-koyeb.koyeb.app\",           \"deployment_group\": \"prod\"         }       ]     },     {       \"id\": \"e38caea5-5acb-4fec-aa65-81749546b470\",       \"name\": \"www\",       \"organization_id\": \"c402bcad-d06d-4fd6-8af2-08b790c0e249\",       \"updated_at\": \"2021-05-04T08:56:40.557792Z\",       \"created_at\": \"2021-05-04T08:56:40.557792Z\",       \"domains\": [         {           \"name\": \"www-koyeb.koyeb.app\",           \"deployment_group\": \"prod\"         }       ]     }   ],   \"limit\": 20,   \"offset\": 0,   \"count\": 2 } ```  # Authentication  The Koyeb API uses API keys to authenticate requests. You can view and manage your API keys in the Koyeb Control Panel.  Your API keys carry many privileges. Take care to keep them secure! Do not share your secret API keys in publicly accessible areas such as GitHub, Slack, client-side code, and so forth.  To make an authenticated request, include a bearer-type Authorization header containing your API key, prefixed with `Bearer `:  ``` Authorization: Bearer <your-api-key> ```  All API requests must be made over HTTPS. Calls made over plain HTTP will fail. API requests without authentication will also fail.  # Errors  We use conventional HTTP response codes to indicate the success or failure of an API request.  In general, codes in the 2xx range indicate success, codes in the 4xx range indicate an error that resulted from the provided information (e.g., a required parameter is missing, resource not found), and codes in the 5xx range indicate an error with our servers.  ## HTTP Status Code Summary  - `200 OK` - Everything worked as expected. - `400 Bad Request` - Often missing a required parameter. - `401 Unauthorized` - No valid API key provided. - `402 Request Failed` - Parameters were valid, but the request failed. - `403 Forbidden` - Insufficient privileges to access the requested resource. - `404 Not Found` - The requested item doesn't exist. - `50x` Server errors - Something went wrong on the API domain's end.  Input and output data must be valid JSON with the appropriate Content-Type header set.  ## Attributes  - code:    - `invalid_argument`: Occur when your request has invalid parameters.   - `unknown_resource`: Occur when the resource doesn't exist.   - `authentication_error`: Arise when there is a problem with authentication.   - `rate_limit_error`: Too many requests hit the API too quickly.   - `authorization_required`: You don't have sufficient right to access the resource.   - `api_error`: API errors use in case of a problem with api domain's servers (extremely uncommon).  - message:    - A human-readable error giving more details about the error  - status:    - The HTTP code returned by the server.  - fields (Optional):    - An array of parameters with a human-readable message giving more details about the error.  ## Errors responses example  Response 400 (application/json)  ``` {   \"status\": 400,   \"code\": \"invalid_argument\",   \"message\": \"Invalid argument\",   \"fields\": [     {       \"field\": \"definition.docker.image\",       \"description\": \"cannot be blank\"     }   ] } ```  Response 401 (application/json)  ``` {   \"status\": 401,   \"code\": \"authentication_error\",   \"message\": \"Request unauthenticated with bearer\" } ```  Response 403 (application/json)  ``` {   \"status\": 403,   \"code\": \"authentication_required\",   \"message\": \"You don't have the requested permission to access to resource.\" } ```   Response 404 (application/json)  ``` {   \"status\": 404,   \"code\": \"unknown_resource\",   \"message\": \"App not found\" } ```  # Pagination  All top-level API resources receive a paginated response. For instance, list Apps, list Services, and others share a standard structure, taking two parameters: limit and offset.  **Paginated request**  Requests against paginated endpoints accept two query string arguments:  * *limit*, a positive integer lower or equal to 100 to select the number of items to display. * *offset*, an integer to indicate the position to start at.  Paginated endpoints usually also accept filters to search and sort results. These filters are documented along with each endpoint documentation. 

API version: 1.0.0
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package koyeb

import (
	"encoding/json"
	"time"
)

// ServiceListItem struct for ServiceListItem
type ServiceListItem struct {
	Id *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
	Type *ServiceType `json:"type,omitempty"`
	OrganizationId *string `json:"organization_id,omitempty"`
	ProjectId *string `json:"project_id,omitempty"`
	AppId *string `json:"app_id,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	Status *ServiceStatus `json:"status,omitempty"`
	Messages []string `json:"messages,omitempty"`
	Version *string `json:"version,omitempty"`
	State *ServiceState `json:"state,omitempty"`
	ActiveDeploymentId *string `json:"active_deployment_id,omitempty"`
	LatestDeploymentId *string `json:"latest_deployment_id,omitempty"`
	LifeCycle *ServiceLifeCycle `json:"life_cycle,omitempty"`
	ServiceAccountId *string `json:"service_account_id,omitempty"`
	// When true, the service account token is mounted only in the init container that fetches secrets at startup; the app and build containers don't get it. Can't be changed after creation.
	ProvisioningOnlyServiceAccount *bool `json:"provisioning_only_service_account,omitempty"`
}

// NewServiceListItem instantiates a new ServiceListItem object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewServiceListItem() *ServiceListItem {
	this := ServiceListItem{}
	var type_ ServiceType = SERVICETYPE_INVALID_TYPE
	this.Type = &type_
	var status ServiceStatus = SERVICESTATUS_STARTING
	this.Status = &status
	return &this
}

// NewServiceListItemWithDefaults instantiates a new ServiceListItem object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewServiceListItemWithDefaults() *ServiceListItem {
	this := ServiceListItem{}
	var type_ ServiceType = SERVICETYPE_INVALID_TYPE
	this.Type = &type_
	var status ServiceStatus = SERVICESTATUS_STARTING
	this.Status = &status
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *ServiceListItem) GetId() string {
	if o == nil || isNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetIdOk() (*string, bool) {
	if o == nil || isNil(o.Id) {
    return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *ServiceListItem) HasId() bool {
	if o != nil && !isNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *ServiceListItem) SetId(v string) {
	o.Id = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ServiceListItem) GetName() string {
	if o == nil || isNil(o.Name) {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetNameOk() (*string, bool) {
	if o == nil || isNil(o.Name) {
    return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ServiceListItem) HasName() bool {
	if o != nil && !isNil(o.Name) {
		return true
	}

	return false
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ServiceListItem) SetName(v string) {
	o.Name = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *ServiceListItem) GetType() ServiceType {
	if o == nil || isNil(o.Type) {
		var ret ServiceType
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetTypeOk() (*ServiceType, bool) {
	if o == nil || isNil(o.Type) {
    return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *ServiceListItem) HasType() bool {
	if o != nil && !isNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given ServiceType and assigns it to the Type field.
func (o *ServiceListItem) SetType(v ServiceType) {
	o.Type = &v
}

// GetOrganizationId returns the OrganizationId field value if set, zero value otherwise.
func (o *ServiceListItem) GetOrganizationId() string {
	if o == nil || isNil(o.OrganizationId) {
		var ret string
		return ret
	}
	return *o.OrganizationId
}

// GetOrganizationIdOk returns a tuple with the OrganizationId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetOrganizationIdOk() (*string, bool) {
	if o == nil || isNil(o.OrganizationId) {
    return nil, false
	}
	return o.OrganizationId, true
}

// HasOrganizationId returns a boolean if a field has been set.
func (o *ServiceListItem) HasOrganizationId() bool {
	if o != nil && !isNil(o.OrganizationId) {
		return true
	}

	return false
}

// SetOrganizationId gets a reference to the given string and assigns it to the OrganizationId field.
func (o *ServiceListItem) SetOrganizationId(v string) {
	o.OrganizationId = &v
}

// GetProjectId returns the ProjectId field value if set, zero value otherwise.
func (o *ServiceListItem) GetProjectId() string {
	if o == nil || isNil(o.ProjectId) {
		var ret string
		return ret
	}
	return *o.ProjectId
}

// GetProjectIdOk returns a tuple with the ProjectId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetProjectIdOk() (*string, bool) {
	if o == nil || isNil(o.ProjectId) {
    return nil, false
	}
	return o.ProjectId, true
}

// HasProjectId returns a boolean if a field has been set.
func (o *ServiceListItem) HasProjectId() bool {
	if o != nil && !isNil(o.ProjectId) {
		return true
	}

	return false
}

// SetProjectId gets a reference to the given string and assigns it to the ProjectId field.
func (o *ServiceListItem) SetProjectId(v string) {
	o.ProjectId = &v
}

// GetAppId returns the AppId field value if set, zero value otherwise.
func (o *ServiceListItem) GetAppId() string {
	if o == nil || isNil(o.AppId) {
		var ret string
		return ret
	}
	return *o.AppId
}

// GetAppIdOk returns a tuple with the AppId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetAppIdOk() (*string, bool) {
	if o == nil || isNil(o.AppId) {
    return nil, false
	}
	return o.AppId, true
}

// HasAppId returns a boolean if a field has been set.
func (o *ServiceListItem) HasAppId() bool {
	if o != nil && !isNil(o.AppId) {
		return true
	}

	return false
}

// SetAppId gets a reference to the given string and assigns it to the AppId field.
func (o *ServiceListItem) SetAppId(v string) {
	o.AppId = &v
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise.
func (o *ServiceListItem) GetUpdatedAt() time.Time {
	if o == nil || isNil(o.UpdatedAt) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || isNil(o.UpdatedAt) {
    return nil, false
	}
	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *ServiceListItem) HasUpdatedAt() bool {
	if o != nil && !isNil(o.UpdatedAt) {
		return true
	}

	return false
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *ServiceListItem) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *ServiceListItem) GetCreatedAt() time.Time {
	if o == nil || isNil(o.CreatedAt) {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || isNil(o.CreatedAt) {
    return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *ServiceListItem) HasCreatedAt() bool {
	if o != nil && !isNil(o.CreatedAt) {
		return true
	}

	return false
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *ServiceListItem) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *ServiceListItem) GetStatus() ServiceStatus {
	if o == nil || isNil(o.Status) {
		var ret ServiceStatus
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetStatusOk() (*ServiceStatus, bool) {
	if o == nil || isNil(o.Status) {
    return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *ServiceListItem) HasStatus() bool {
	if o != nil && !isNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given ServiceStatus and assigns it to the Status field.
func (o *ServiceListItem) SetStatus(v ServiceStatus) {
	o.Status = &v
}

// GetMessages returns the Messages field value if set, zero value otherwise.
func (o *ServiceListItem) GetMessages() []string {
	if o == nil || isNil(o.Messages) {
		var ret []string
		return ret
	}
	return o.Messages
}

// GetMessagesOk returns a tuple with the Messages field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetMessagesOk() ([]string, bool) {
	if o == nil || isNil(o.Messages) {
    return nil, false
	}
	return o.Messages, true
}

// HasMessages returns a boolean if a field has been set.
func (o *ServiceListItem) HasMessages() bool {
	if o != nil && !isNil(o.Messages) {
		return true
	}

	return false
}

// SetMessages gets a reference to the given []string and assigns it to the Messages field.
func (o *ServiceListItem) SetMessages(v []string) {
	o.Messages = v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *ServiceListItem) GetVersion() string {
	if o == nil || isNil(o.Version) {
		var ret string
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetVersionOk() (*string, bool) {
	if o == nil || isNil(o.Version) {
    return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *ServiceListItem) HasVersion() bool {
	if o != nil && !isNil(o.Version) {
		return true
	}

	return false
}

// SetVersion gets a reference to the given string and assigns it to the Version field.
func (o *ServiceListItem) SetVersion(v string) {
	o.Version = &v
}

// GetState returns the State field value if set, zero value otherwise.
func (o *ServiceListItem) GetState() ServiceState {
	if o == nil || isNil(o.State) {
		var ret ServiceState
		return ret
	}
	return *o.State
}

// GetStateOk returns a tuple with the State field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetStateOk() (*ServiceState, bool) {
	if o == nil || isNil(o.State) {
    return nil, false
	}
	return o.State, true
}

// HasState returns a boolean if a field has been set.
func (o *ServiceListItem) HasState() bool {
	if o != nil && !isNil(o.State) {
		return true
	}

	return false
}

// SetState gets a reference to the given ServiceState and assigns it to the State field.
func (o *ServiceListItem) SetState(v ServiceState) {
	o.State = &v
}

// GetActiveDeploymentId returns the ActiveDeploymentId field value if set, zero value otherwise.
func (o *ServiceListItem) GetActiveDeploymentId() string {
	if o == nil || isNil(o.ActiveDeploymentId) {
		var ret string
		return ret
	}
	return *o.ActiveDeploymentId
}

// GetActiveDeploymentIdOk returns a tuple with the ActiveDeploymentId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetActiveDeploymentIdOk() (*string, bool) {
	if o == nil || isNil(o.ActiveDeploymentId) {
    return nil, false
	}
	return o.ActiveDeploymentId, true
}

// HasActiveDeploymentId returns a boolean if a field has been set.
func (o *ServiceListItem) HasActiveDeploymentId() bool {
	if o != nil && !isNil(o.ActiveDeploymentId) {
		return true
	}

	return false
}

// SetActiveDeploymentId gets a reference to the given string and assigns it to the ActiveDeploymentId field.
func (o *ServiceListItem) SetActiveDeploymentId(v string) {
	o.ActiveDeploymentId = &v
}

// GetLatestDeploymentId returns the LatestDeploymentId field value if set, zero value otherwise.
func (o *ServiceListItem) GetLatestDeploymentId() string {
	if o == nil || isNil(o.LatestDeploymentId) {
		var ret string
		return ret
	}
	return *o.LatestDeploymentId
}

// GetLatestDeploymentIdOk returns a tuple with the LatestDeploymentId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetLatestDeploymentIdOk() (*string, bool) {
	if o == nil || isNil(o.LatestDeploymentId) {
    return nil, false
	}
	return o.LatestDeploymentId, true
}

// HasLatestDeploymentId returns a boolean if a field has been set.
func (o *ServiceListItem) HasLatestDeploymentId() bool {
	if o != nil && !isNil(o.LatestDeploymentId) {
		return true
	}

	return false
}

// SetLatestDeploymentId gets a reference to the given string and assigns it to the LatestDeploymentId field.
func (o *ServiceListItem) SetLatestDeploymentId(v string) {
	o.LatestDeploymentId = &v
}

// GetLifeCycle returns the LifeCycle field value if set, zero value otherwise.
func (o *ServiceListItem) GetLifeCycle() ServiceLifeCycle {
	if o == nil || isNil(o.LifeCycle) {
		var ret ServiceLifeCycle
		return ret
	}
	return *o.LifeCycle
}

// GetLifeCycleOk returns a tuple with the LifeCycle field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetLifeCycleOk() (*ServiceLifeCycle, bool) {
	if o == nil || isNil(o.LifeCycle) {
    return nil, false
	}
	return o.LifeCycle, true
}

// HasLifeCycle returns a boolean if a field has been set.
func (o *ServiceListItem) HasLifeCycle() bool {
	if o != nil && !isNil(o.LifeCycle) {
		return true
	}

	return false
}

// SetLifeCycle gets a reference to the given ServiceLifeCycle and assigns it to the LifeCycle field.
func (o *ServiceListItem) SetLifeCycle(v ServiceLifeCycle) {
	o.LifeCycle = &v
}

// GetServiceAccountId returns the ServiceAccountId field value if set, zero value otherwise.
func (o *ServiceListItem) GetServiceAccountId() string {
	if o == nil || isNil(o.ServiceAccountId) {
		var ret string
		return ret
	}
	return *o.ServiceAccountId
}

// GetServiceAccountIdOk returns a tuple with the ServiceAccountId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetServiceAccountIdOk() (*string, bool) {
	if o == nil || isNil(o.ServiceAccountId) {
    return nil, false
	}
	return o.ServiceAccountId, true
}

// HasServiceAccountId returns a boolean if a field has been set.
func (o *ServiceListItem) HasServiceAccountId() bool {
	if o != nil && !isNil(o.ServiceAccountId) {
		return true
	}

	return false
}

// SetServiceAccountId gets a reference to the given string and assigns it to the ServiceAccountId field.
func (o *ServiceListItem) SetServiceAccountId(v string) {
	o.ServiceAccountId = &v
}

// GetProvisioningOnlyServiceAccount returns the ProvisioningOnlyServiceAccount field value if set, zero value otherwise.
func (o *ServiceListItem) GetProvisioningOnlyServiceAccount() bool {
	if o == nil || isNil(o.ProvisioningOnlyServiceAccount) {
		var ret bool
		return ret
	}
	return *o.ProvisioningOnlyServiceAccount
}

// GetProvisioningOnlyServiceAccountOk returns a tuple with the ProvisioningOnlyServiceAccount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceListItem) GetProvisioningOnlyServiceAccountOk() (*bool, bool) {
	if o == nil || isNil(o.ProvisioningOnlyServiceAccount) {
    return nil, false
	}
	return o.ProvisioningOnlyServiceAccount, true
}

// HasProvisioningOnlyServiceAccount returns a boolean if a field has been set.
func (o *ServiceListItem) HasProvisioningOnlyServiceAccount() bool {
	if o != nil && !isNil(o.ProvisioningOnlyServiceAccount) {
		return true
	}

	return false
}

// SetProvisioningOnlyServiceAccount gets a reference to the given bool and assigns it to the ProvisioningOnlyServiceAccount field.
func (o *ServiceListItem) SetProvisioningOnlyServiceAccount(v bool) {
	o.ProvisioningOnlyServiceAccount = &v
}

func (o ServiceListItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
	if !isNil(o.Type) {
		toSerialize["type"] = o.Type
	}
	if !isNil(o.OrganizationId) {
		toSerialize["organization_id"] = o.OrganizationId
	}
	if !isNil(o.ProjectId) {
		toSerialize["project_id"] = o.ProjectId
	}
	if !isNil(o.AppId) {
		toSerialize["app_id"] = o.AppId
	}
	if !isNil(o.UpdatedAt) {
		toSerialize["updated_at"] = o.UpdatedAt
	}
	if !isNil(o.CreatedAt) {
		toSerialize["created_at"] = o.CreatedAt
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.Messages) {
		toSerialize["messages"] = o.Messages
	}
	if !isNil(o.Version) {
		toSerialize["version"] = o.Version
	}
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	if !isNil(o.ActiveDeploymentId) {
		toSerialize["active_deployment_id"] = o.ActiveDeploymentId
	}
	if !isNil(o.LatestDeploymentId) {
		toSerialize["latest_deployment_id"] = o.LatestDeploymentId
	}
	if !isNil(o.LifeCycle) {
		toSerialize["life_cycle"] = o.LifeCycle
	}
	if !isNil(o.ServiceAccountId) {
		toSerialize["service_account_id"] = o.ServiceAccountId
	}
	if !isNil(o.ProvisioningOnlyServiceAccount) {
		toSerialize["provisioning_only_service_account"] = o.ProvisioningOnlyServiceAccount
	}
	return json.Marshal(toSerialize)
}

type NullableServiceListItem struct {
	value *ServiceListItem
	isSet bool
}

func (v NullableServiceListItem) Get() *ServiceListItem {
	return v.value
}

func (v *NullableServiceListItem) Set(val *ServiceListItem) {
	v.value = val
	v.isSet = true
}

func (v NullableServiceListItem) IsSet() bool {
	return v.isSet
}

func (v *NullableServiceListItem) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableServiceListItem(val *ServiceListItem) *NullableServiceListItem {
	return &NullableServiceListItem{value: val, isSet: true}
}

func (v NullableServiceListItem) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableServiceListItem) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


