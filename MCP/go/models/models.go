package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// CidrRoutingConfig represents the CidrRoutingConfig schema from the OpenAPI specification
type CidrRoutingConfig struct {
	Collectionid interface{} `json:"CollectionId"`
	Locationname interface{} `json:"LocationName"`
}

// ListCidrLocationsRequest represents the ListCidrLocationsRequest schema from the OpenAPI specification
type ListCidrLocationsRequest struct {
}

// GetTrafficPolicyResponse represents the GetTrafficPolicyResponse schema from the OpenAPI specification
type GetTrafficPolicyResponse struct {
	Trafficpolicy interface{} `json:"TrafficPolicy"`
}

// HealthCheck represents the HealthCheck schema from the OpenAPI specification
type HealthCheck struct {
	Id interface{} `json:"Id"`
	Linkedservice interface{} `json:"LinkedService,omitempty"`
	Callerreference interface{} `json:"CallerReference"`
	Cloudwatchalarmconfiguration interface{} `json:"CloudWatchAlarmConfiguration,omitempty"`
	Healthcheckconfig interface{} `json:"HealthCheckConfig"`
	Healthcheckversion interface{} `json:"HealthCheckVersion"`
}

// Dimension represents the Dimension schema from the OpenAPI specification
type Dimension struct {
	Value interface{} `json:"Value"`
	Name interface{} `json:"Name"`
}

// AssociateVPCWithHostedZoneResponse represents the AssociateVPCWithHostedZoneResponse schema from the OpenAPI specification
type AssociateVPCWithHostedZoneResponse struct {
	Changeinfo interface{} `json:"ChangeInfo"`
}

// GetHostedZoneResponse represents the GetHostedZoneResponse schema from the OpenAPI specification
type GetHostedZoneResponse struct {
	Vpcs interface{} `json:"VPCs,omitempty"`
	Delegationset interface{} `json:"DelegationSet,omitempty"`
	Hostedzone interface{} `json:"HostedZone"`
}

// ListHealthChecksResponse represents the ListHealthChecksResponse schema from the OpenAPI specification
type ListHealthChecksResponse struct {
	Healthchecks interface{} `json:"HealthChecks"`
	Istruncated interface{} `json:"IsTruncated"`
	Marker interface{} `json:"Marker"`
	Maxitems interface{} `json:"MaxItems"`
	Nextmarker interface{} `json:"NextMarker,omitempty"`
}

// HostedZoneLimit represents the HostedZoneLimit schema from the OpenAPI specification
type HostedZoneLimit struct {
	TypeField interface{} `json:"Type"`
	Value interface{} `json:"Value"`
}

// KeySigningKey represents the KeySigningKey schema from the OpenAPI specification
type KeySigningKey struct {
	Digestvalue interface{} `json:"DigestValue,omitempty"`
	Createddate interface{} `json:"CreatedDate,omitempty"`
	Flag interface{} `json:"Flag,omitempty"`
	Signingalgorithmmnemonic interface{} `json:"SigningAlgorithmMnemonic,omitempty"`
	Signingalgorithmtype interface{} `json:"SigningAlgorithmType,omitempty"`
	Lastmodifieddate interface{} `json:"LastModifiedDate,omitempty"`
	Dnskeyrecord interface{} `json:"DNSKEYRecord,omitempty"`
	Publickey interface{} `json:"PublicKey,omitempty"`
	Dsrecord interface{} `json:"DSRecord,omitempty"`
	Statusmessage interface{} `json:"StatusMessage,omitempty"`
	Status interface{} `json:"Status,omitempty"`
	Name interface{} `json:"Name,omitempty"`
	Digestalgorithmtype interface{} `json:"DigestAlgorithmType,omitempty"`
	Keytag interface{} `json:"KeyTag,omitempty"`
	Digestalgorithmmnemonic interface{} `json:"DigestAlgorithmMnemonic,omitempty"`
	Kmsarn interface{} `json:"KmsArn,omitempty"`
}

// DeleteQueryLoggingConfigRequest represents the DeleteQueryLoggingConfigRequest schema from the OpenAPI specification
type DeleteQueryLoggingConfigRequest struct {
}

// ChangeCidrCollectionRequest represents the ChangeCidrCollectionRequest schema from the OpenAPI specification
type ChangeCidrCollectionRequest struct {
	Changes interface{} `json:"Changes"`
	Collectionversion interface{} `json:"CollectionVersion,omitempty"`
}

// GetHostedZoneCountRequest represents the GetHostedZoneCountRequest schema from the OpenAPI specification
type GetHostedZoneCountRequest struct {
}

// ListQueryLoggingConfigsResponse represents the ListQueryLoggingConfigsResponse schema from the OpenAPI specification
type ListQueryLoggingConfigsResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Queryloggingconfigs interface{} `json:"QueryLoggingConfigs"`
}

// HostedZoneSummary represents the HostedZoneSummary schema from the OpenAPI specification
type HostedZoneSummary struct {
	Hostedzoneid interface{} `json:"HostedZoneId"`
	Name interface{} `json:"Name"`
	Owner interface{} `json:"Owner"`
}

// DeleteVPCAssociationAuthorizationResponse represents the DeleteVPCAssociationAuthorizationResponse schema from the OpenAPI specification
type DeleteVPCAssociationAuthorizationResponse struct {
}

// CreateCidrCollectionResponse represents the CreateCidrCollectionResponse schema from the OpenAPI specification
type CreateCidrCollectionResponse struct {
	Collection interface{} `json:"Collection,omitempty"`
}

// DNSSECStatus represents the DNSSECStatus schema from the OpenAPI specification
type DNSSECStatus struct {
	Servesignature interface{} `json:"ServeSignature,omitempty"`
	Statusmessage interface{} `json:"StatusMessage,omitempty"`
}

// ListVPCAssociationAuthorizationsResponse represents the ListVPCAssociationAuthorizationsResponse schema from the OpenAPI specification
type ListVPCAssociationAuthorizationsResponse struct {
	Hostedzoneid interface{} `json:"HostedZoneId"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Vpcs interface{} `json:"VPCs"`
}

// Tag represents the Tag schema from the OpenAPI specification
type Tag struct {
	Value interface{} `json:"Value,omitempty"`
	Key interface{} `json:"Key,omitempty"`
}

// HealthCheckConfig represents the HealthCheckConfig schema from the OpenAPI specification
type HealthCheckConfig struct {
	Insufficientdatahealthstatus interface{} `json:"InsufficientDataHealthStatus,omitempty"`
	Alarmidentifier interface{} `json:"AlarmIdentifier,omitempty"`
	Childhealthchecks interface{} `json:"ChildHealthChecks,omitempty"`
	Healththreshold interface{} `json:"HealthThreshold,omitempty"`
	Requestinterval interface{} `json:"RequestInterval,omitempty"`
	Resourcepath interface{} `json:"ResourcePath,omitempty"`
	Inverted interface{} `json:"Inverted,omitempty"`
	Port interface{} `json:"Port,omitempty"`
	TypeField interface{} `json:"Type"`
	Enablesni interface{} `json:"EnableSNI,omitempty"`
	Ipaddress interface{} `json:"IPAddress,omitempty"`
	Routingcontrolarn interface{} `json:"RoutingControlArn,omitempty"`
	Disabled interface{} `json:"Disabled,omitempty"`
	Failurethreshold interface{} `json:"FailureThreshold,omitempty"`
	Searchstring interface{} `json:"SearchString,omitempty"`
	Measurelatency interface{} `json:"MeasureLatency,omitempty"`
	Fullyqualifieddomainname interface{} `json:"FullyQualifiedDomainName,omitempty"`
	Regions interface{} `json:"Regions,omitempty"`
}

// AliasTarget represents the AliasTarget schema from the OpenAPI specification
type AliasTarget struct {
	Dnsname interface{} `json:"DNSName"`
	Evaluatetargethealth interface{} `json:"EvaluateTargetHealth"`
	Hostedzoneid interface{} `json:"HostedZoneId"`
}

// ListCidrBlocksResponse represents the ListCidrBlocksResponse schema from the OpenAPI specification
type ListCidrBlocksResponse struct {
	Cidrblocks interface{} `json:"CidrBlocks,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// Change represents the Change schema from the OpenAPI specification
type Change struct {
	Action interface{} `json:"Action"`
	Resourcerecordset interface{} `json:"ResourceRecordSet"`
}

// GetGeoLocationRequest represents the GetGeoLocationRequest schema from the OpenAPI specification
type GetGeoLocationRequest struct {
}

// GetCheckerIpRangesRequest represents the GetCheckerIpRangesRequest schema from the OpenAPI specification
type GetCheckerIpRangesRequest struct {
}

// GetTrafficPolicyRequest represents the GetTrafficPolicyRequest schema from the OpenAPI specification
type GetTrafficPolicyRequest struct {
}

// GetReusableDelegationSetResponse represents the GetReusableDelegationSetResponse schema from the OpenAPI specification
type GetReusableDelegationSetResponse struct {
	Delegationset interface{} `json:"DelegationSet"`
}

// DeleteHostedZoneRequest represents the DeleteHostedZoneRequest schema from the OpenAPI specification
type DeleteHostedZoneRequest struct {
}

// ListTrafficPolicyVersionsRequest represents the ListTrafficPolicyVersionsRequest schema from the OpenAPI specification
type ListTrafficPolicyVersionsRequest struct {
}

// GetHostedZoneCountResponse represents the GetHostedZoneCountResponse schema from the OpenAPI specification
type GetHostedZoneCountResponse struct {
	Hostedzonecount interface{} `json:"HostedZoneCount"`
}

// ListTrafficPoliciesResponse represents the ListTrafficPoliciesResponse schema from the OpenAPI specification
type ListTrafficPoliciesResponse struct {
	Trafficpolicysummaries interface{} `json:"TrafficPolicySummaries"`
	Istruncated interface{} `json:"IsTruncated"`
	Maxitems interface{} `json:"MaxItems"`
	Trafficpolicyidmarker interface{} `json:"TrafficPolicyIdMarker"`
}

// CreateCidrCollectionRequest represents the CreateCidrCollectionRequest schema from the OpenAPI specification
type CreateCidrCollectionRequest struct {
	Name interface{} `json:"Name"`
	Callerreference interface{} `json:"CallerReference"`
}

// ListTrafficPolicyInstancesByHostedZoneRequest represents the ListTrafficPolicyInstancesByHostedZoneRequest schema from the OpenAPI specification
type ListTrafficPolicyInstancesByHostedZoneRequest struct {
}

// CreateVPCAssociationAuthorizationRequest represents the CreateVPCAssociationAuthorizationRequest schema from the OpenAPI specification
type CreateVPCAssociationAuthorizationRequest struct {
	Vpc interface{} `json:"VPC"`
}

// ListGeoLocationsRequest represents the ListGeoLocationsRequest schema from the OpenAPI specification
type ListGeoLocationsRequest struct {
}

// CreateHostedZoneRequest represents the CreateHostedZoneRequest schema from the OpenAPI specification
type CreateHostedZoneRequest struct {
	Name interface{} `json:"Name"`
	Vpc interface{} `json:"VPC,omitempty"`
	Callerreference interface{} `json:"CallerReference"`
	Delegationsetid interface{} `json:"DelegationSetId,omitempty"`
	Hostedzoneconfig interface{} `json:"HostedZoneConfig,omitempty"`
}

// AssociateVPCWithHostedZoneRequest represents the AssociateVPCWithHostedZoneRequest schema from the OpenAPI specification
type AssociateVPCWithHostedZoneRequest struct {
	Comment interface{} `json:"Comment,omitempty"`
	Vpc interface{} `json:"VPC"`
}

// ListTrafficPoliciesRequest represents the ListTrafficPoliciesRequest schema from the OpenAPI specification
type ListTrafficPoliciesRequest struct {
}

// CreateHostedZoneResponse represents the CreateHostedZoneResponse schema from the OpenAPI specification
type CreateHostedZoneResponse struct {
	Vpc interface{} `json:"VPC,omitempty"`
	Changeinfo interface{} `json:"ChangeInfo"`
	Delegationset interface{} `json:"DelegationSet"`
	Hostedzone interface{} `json:"HostedZone"`
}

// ListReusableDelegationSetsRequest represents the ListReusableDelegationSetsRequest schema from the OpenAPI specification
type ListReusableDelegationSetsRequest struct {
}

// DeleteKeySigningKeyRequest represents the DeleteKeySigningKeyRequest schema from the OpenAPI specification
type DeleteKeySigningKeyRequest struct {
}

// GetDNSSECResponse represents the GetDNSSECResponse schema from the OpenAPI specification
type GetDNSSECResponse struct {
	Status interface{} `json:"Status"`
	Keysigningkeys interface{} `json:"KeySigningKeys"`
}

// UpdateTrafficPolicyInstanceRequest represents the UpdateTrafficPolicyInstanceRequest schema from the OpenAPI specification
type UpdateTrafficPolicyInstanceRequest struct {
	Ttl interface{} `json:"TTL"`
	Trafficpolicyid interface{} `json:"TrafficPolicyId"`
	Trafficpolicyversion interface{} `json:"TrafficPolicyVersion"`
}

// ListTrafficPolicyVersionsResponse represents the ListTrafficPolicyVersionsResponse schema from the OpenAPI specification
type ListTrafficPolicyVersionsResponse struct {
	Trafficpolicyversionmarker interface{} `json:"TrafficPolicyVersionMarker"`
	Istruncated interface{} `json:"IsTruncated"`
	Maxitems interface{} `json:"MaxItems"`
	Trafficpolicies interface{} `json:"TrafficPolicies"`
}

// CreateKeySigningKeyResponse represents the CreateKeySigningKeyResponse schema from the OpenAPI specification
type CreateKeySigningKeyResponse struct {
	Keysigningkey interface{} `json:"KeySigningKey"`
	Changeinfo ChangeInfo `json:"ChangeInfo"` // A complex type that describes change information about changes made to your hosted zone.
}

// UpdateTrafficPolicyInstanceResponse represents the UpdateTrafficPolicyInstanceResponse schema from the OpenAPI specification
type UpdateTrafficPolicyInstanceResponse struct {
	Trafficpolicyinstance interface{} `json:"TrafficPolicyInstance"`
}

// GetHostedZoneLimitResponse represents the GetHostedZoneLimitResponse schema from the OpenAPI specification
type GetHostedZoneLimitResponse struct {
	Count interface{} `json:"Count"`
	Limit interface{} `json:"Limit"`
}

// ListResourceRecordSetsResponse represents the ListResourceRecordSetsResponse schema from the OpenAPI specification
type ListResourceRecordSetsResponse struct {
	Nextrecordidentifier interface{} `json:"NextRecordIdentifier,omitempty"`
	Nextrecordname interface{} `json:"NextRecordName,omitempty"`
	Nextrecordtype interface{} `json:"NextRecordType,omitempty"`
	Resourcerecordsets interface{} `json:"ResourceRecordSets"`
	Istruncated interface{} `json:"IsTruncated"`
	Maxitems interface{} `json:"MaxItems"`
}

// DeleteReusableDelegationSetResponse represents the DeleteReusableDelegationSetResponse schema from the OpenAPI specification
type DeleteReusableDelegationSetResponse struct {
}

// GetHealthCheckStatusResponse represents the GetHealthCheckStatusResponse schema from the OpenAPI specification
type GetHealthCheckStatusResponse struct {
	Healthcheckobservations interface{} `json:"HealthCheckObservations"`
}

// HostedZoneOwner represents the HostedZoneOwner schema from the OpenAPI specification
type HostedZoneOwner struct {
	Owningaccount interface{} `json:"OwningAccount,omitempty"`
	Owningservice interface{} `json:"OwningService,omitempty"`
}

// CreateHealthCheckRequest represents the CreateHealthCheckRequest schema from the OpenAPI specification
type CreateHealthCheckRequest struct {
	Callerreference interface{} `json:"CallerReference"`
	Healthcheckconfig interface{} `json:"HealthCheckConfig"`
}

// GetHealthCheckStatusRequest represents the GetHealthCheckStatusRequest schema from the OpenAPI specification
type GetHealthCheckStatusRequest struct {
}

// UpdateHealthCheckResponse represents the UpdateHealthCheckResponse schema from the OpenAPI specification
type UpdateHealthCheckResponse struct {
	Healthcheck interface{} `json:"HealthCheck"`
}

// UpdateTrafficPolicyCommentRequest represents the UpdateTrafficPolicyCommentRequest schema from the OpenAPI specification
type UpdateTrafficPolicyCommentRequest struct {
	Comment interface{} `json:"Comment"`
}

// ListReusableDelegationSetsResponse represents the ListReusableDelegationSetsResponse schema from the OpenAPI specification
type ListReusableDelegationSetsResponse struct {
	Istruncated interface{} `json:"IsTruncated"`
	Marker interface{} `json:"Marker"`
	Maxitems interface{} `json:"MaxItems"`
	Nextmarker interface{} `json:"NextMarker,omitempty"`
	Delegationsets interface{} `json:"DelegationSets"`
}

// TrafficPolicyInstance represents the TrafficPolicyInstance schema from the OpenAPI specification
type TrafficPolicyInstance struct {
	Name interface{} `json:"Name"`
	State interface{} `json:"State"`
	Trafficpolicyid interface{} `json:"TrafficPolicyId"`
	Trafficpolicytype interface{} `json:"TrafficPolicyType"`
	Hostedzoneid interface{} `json:"HostedZoneId"`
	Message interface{} `json:"Message"`
	Ttl interface{} `json:"TTL"`
	Trafficpolicyversion interface{} `json:"TrafficPolicyVersion"`
	Id interface{} `json:"Id"`
}

// GetHostedZoneRequest represents the GetHostedZoneRequest schema from the OpenAPI specification
type GetHostedZoneRequest struct {
}

// GetTrafficPolicyInstanceCountRequest represents the GetTrafficPolicyInstanceCountRequest schema from the OpenAPI specification
type GetTrafficPolicyInstanceCountRequest struct {
}

// GetDNSSECRequest represents the GetDNSSECRequest schema from the OpenAPI specification
type GetDNSSECRequest struct {
}

// UpdateHostedZoneCommentResponse represents the UpdateHostedZoneCommentResponse schema from the OpenAPI specification
type UpdateHostedZoneCommentResponse struct {
	Hostedzone interface{} `json:"HostedZone"`
}

// ChangeResourceRecordSetsResponse represents the ChangeResourceRecordSetsResponse schema from the OpenAPI specification
type ChangeResourceRecordSetsResponse struct {
	Changeinfo interface{} `json:"ChangeInfo"`
}

// ChangeCidrCollectionResponse represents the ChangeCidrCollectionResponse schema from the OpenAPI specification
type ChangeCidrCollectionResponse struct {
	Id interface{} `json:"Id"`
}

// CidrCollection represents the CidrCollection schema from the OpenAPI specification
type CidrCollection struct {
	Version interface{} `json:"Version,omitempty"`
	Arn interface{} `json:"Arn,omitempty"`
	Id interface{} `json:"Id,omitempty"`
	Name interface{} `json:"Name,omitempty"`
}

// DeactivateKeySigningKeyRequest represents the DeactivateKeySigningKeyRequest schema from the OpenAPI specification
type DeactivateKeySigningKeyRequest struct {
}

// DisableHostedZoneDNSSECResponse represents the DisableHostedZoneDNSSECResponse schema from the OpenAPI specification
type DisableHostedZoneDNSSECResponse struct {
	Changeinfo ChangeInfo `json:"ChangeInfo"` // A complex type that describes change information about changes made to your hosted zone.
}

// ReusableDelegationSetLimit represents the ReusableDelegationSetLimit schema from the OpenAPI specification
type ReusableDelegationSetLimit struct {
	TypeField interface{} `json:"Type"`
	Value interface{} `json:"Value"`
}

// GetChangeResponse represents the GetChangeResponse schema from the OpenAPI specification
type GetChangeResponse struct {
	Changeinfo interface{} `json:"ChangeInfo"`
}

// ChangeTagsForResourceRequest represents the ChangeTagsForResourceRequest schema from the OpenAPI specification
type ChangeTagsForResourceRequest struct {
	Removetagkeys interface{} `json:"RemoveTagKeys,omitempty"`
	Addtags interface{} `json:"AddTags,omitempty"`
}

// DeleteHealthCheckRequest represents the DeleteHealthCheckRequest schema from the OpenAPI specification
type DeleteHealthCheckRequest struct {
}

// GetHostedZoneLimitRequest represents the GetHostedZoneLimitRequest schema from the OpenAPI specification
type GetHostedZoneLimitRequest struct {
}

// GetCheckerIpRangesResponse represents the GetCheckerIpRangesResponse schema from the OpenAPI specification
type GetCheckerIpRangesResponse struct {
	Checkeripranges interface{} `json:"CheckerIpRanges"`
}

// GetTrafficPolicyInstanceCountResponse represents the GetTrafficPolicyInstanceCountResponse schema from the OpenAPI specification
type GetTrafficPolicyInstanceCountResponse struct {
	Trafficpolicyinstancecount interface{} `json:"TrafficPolicyInstanceCount"`
}

// DeleteCidrCollectionRequest represents the DeleteCidrCollectionRequest schema from the OpenAPI specification
type DeleteCidrCollectionRequest struct {
}

// DeleteReusableDelegationSetRequest represents the DeleteReusableDelegationSetRequest schema from the OpenAPI specification
type DeleteReusableDelegationSetRequest struct {
}

// UpdateHealthCheckRequest represents the UpdateHealthCheckRequest schema from the OpenAPI specification
type UpdateHealthCheckRequest struct {
	Enablesni interface{} `json:"EnableSNI,omitempty"`
	Searchstring interface{} `json:"SearchString,omitempty"`
	Failurethreshold interface{} `json:"FailureThreshold,omitempty"`
	Healthcheckversion interface{} `json:"HealthCheckVersion,omitempty"`
	Childhealthchecks interface{} `json:"ChildHealthChecks,omitempty"`
	Disabled interface{} `json:"Disabled,omitempty"`
	Ipaddress interface{} `json:"IPAddress,omitempty"`
	Alarmidentifier interface{} `json:"AlarmIdentifier,omitempty"`
	Inverted interface{} `json:"Inverted,omitempty"`
	Healththreshold interface{} `json:"HealthThreshold,omitempty"`
	Regions interface{} `json:"Regions,omitempty"`
	Resetelements interface{} `json:"ResetElements,omitempty"`
	Resourcepath interface{} `json:"ResourcePath,omitempty"`
	Fullyqualifieddomainname interface{} `json:"FullyQualifiedDomainName,omitempty"`
	Insufficientdatahealthstatus interface{} `json:"InsufficientDataHealthStatus,omitempty"`
	Port interface{} `json:"Port,omitempty"`
}

// HostedZoneConfig represents the HostedZoneConfig schema from the OpenAPI specification
type HostedZoneConfig struct {
	Comment interface{} `json:"Comment,omitempty"`
	Privatezone interface{} `json:"PrivateZone,omitempty"`
}

// DeleteTrafficPolicyResponse represents the DeleteTrafficPolicyResponse schema from the OpenAPI specification
type DeleteTrafficPolicyResponse struct {
}

// GetChangeRequest represents the GetChangeRequest schema from the OpenAPI specification
type GetChangeRequest struct {
}

// GetHealthCheckCountRequest represents the GetHealthCheckCountRequest schema from the OpenAPI specification
type GetHealthCheckCountRequest struct {
}

// CidrCollectionChange represents the CidrCollectionChange schema from the OpenAPI specification
type CidrCollectionChange struct {
	Action interface{} `json:"Action"`
	Cidrlist interface{} `json:"CidrList"`
	Locationname interface{} `json:"LocationName"`
}

// ListTagsForResourcesResponse represents the ListTagsForResourcesResponse schema from the OpenAPI specification
type ListTagsForResourcesResponse struct {
	Resourcetagsets interface{} `json:"ResourceTagSets"`
}

// GetHealthCheckCountResponse represents the GetHealthCheckCountResponse schema from the OpenAPI specification
type GetHealthCheckCountResponse struct {
	Healthcheckcount interface{} `json:"HealthCheckCount"`
}

// CreateTrafficPolicyInstanceResponse represents the CreateTrafficPolicyInstanceResponse schema from the OpenAPI specification
type CreateTrafficPolicyInstanceResponse struct {
	Trafficpolicyinstance interface{} `json:"TrafficPolicyInstance"`
}

// UpdateHostedZoneCommentRequest represents the UpdateHostedZoneCommentRequest schema from the OpenAPI specification
type UpdateHostedZoneCommentRequest struct {
	Comment interface{} `json:"Comment,omitempty"`
}

// ListTrafficPolicyInstancesResponse represents the ListTrafficPolicyInstancesResponse schema from the OpenAPI specification
type ListTrafficPolicyInstancesResponse struct {
	Istruncated interface{} `json:"IsTruncated"`
	Maxitems interface{} `json:"MaxItems"`
	Trafficpolicyinstancenamemarker interface{} `json:"TrafficPolicyInstanceNameMarker,omitempty"`
	Trafficpolicyinstancetypemarker interface{} `json:"TrafficPolicyInstanceTypeMarker,omitempty"`
	Trafficpolicyinstances interface{} `json:"TrafficPolicyInstances"`
	Hostedzoneidmarker interface{} `json:"HostedZoneIdMarker,omitempty"`
}

// UpdateTrafficPolicyCommentResponse represents the UpdateTrafficPolicyCommentResponse schema from the OpenAPI specification
type UpdateTrafficPolicyCommentResponse struct {
	Trafficpolicy interface{} `json:"TrafficPolicy"`
}

// StatusReport represents the StatusReport schema from the OpenAPI specification
type StatusReport struct {
	Checkedtime interface{} `json:"CheckedTime,omitempty"`
	Status interface{} `json:"Status,omitempty"`
}

// TestDNSAnswerResponse represents the TestDNSAnswerResponse schema from the OpenAPI specification
type TestDNSAnswerResponse struct {
	Responsecode interface{} `json:"ResponseCode"`
	Nameserver interface{} `json:"Nameserver"`
	Protocol interface{} `json:"Protocol"`
	Recorddata interface{} `json:"RecordData"`
	Recordname interface{} `json:"RecordName"`
	Recordtype interface{} `json:"RecordType"`
}

// CreateVPCAssociationAuthorizationResponse represents the CreateVPCAssociationAuthorizationResponse schema from the OpenAPI specification
type CreateVPCAssociationAuthorizationResponse struct {
	Hostedzoneid interface{} `json:"HostedZoneId"`
	Vpc interface{} `json:"VPC"`
}

// TrafficPolicySummary represents the TrafficPolicySummary schema from the OpenAPI specification
type TrafficPolicySummary struct {
	TypeField interface{} `json:"Type"`
	Id interface{} `json:"Id"`
	Latestversion interface{} `json:"LatestVersion"`
	Name interface{} `json:"Name"`
	Trafficpolicycount interface{} `json:"TrafficPolicyCount"`
}

// VPC represents the VPC schema from the OpenAPI specification
type VPC struct {
	Vpcid string `json:"VPCId,omitempty"` // (Private hosted zones only) The ID of an Amazon VPC.
	Vpcregion interface{} `json:"VPCRegion,omitempty"`
}

// ListTagsForResourcesRequest represents the ListTagsForResourcesRequest schema from the OpenAPI specification
type ListTagsForResourcesRequest struct {
	Resourceids interface{} `json:"ResourceIds"`
}

// CreateKeySigningKeyRequest represents the CreateKeySigningKeyRequest schema from the OpenAPI specification
type CreateKeySigningKeyRequest struct {
	Hostedzoneid interface{} `json:"HostedZoneId"`
	Keymanagementservicearn interface{} `json:"KeyManagementServiceArn"`
	Name interface{} `json:"Name"`
	Status interface{} `json:"Status"`
	Callerreference interface{} `json:"CallerReference"`
}

// ListCidrBlocksRequest represents the ListCidrBlocksRequest schema from the OpenAPI specification
type ListCidrBlocksRequest struct {
}

// ResourceRecordSet represents the ResourceRecordSet schema from the OpenAPI specification
type ResourceRecordSet struct {
	Region interface{} `json:"Region,omitempty"`
	Setidentifier interface{} `json:"SetIdentifier,omitempty"`
	Multivalueanswer interface{} `json:"MultiValueAnswer,omitempty"`
	Ttl interface{} `json:"TTL,omitempty"`
	TypeField interface{} `json:"Type"`
	Failover interface{} `json:"Failover,omitempty"`
	Name interface{} `json:"Name"`
	Trafficpolicyinstanceid interface{} `json:"TrafficPolicyInstanceId,omitempty"`
	Weight interface{} `json:"Weight,omitempty"`
	Cidrroutingconfig CidrRoutingConfig `json:"CidrRoutingConfig,omitempty"` // <p>The object that is specified in resource record set object when you are linking a resource record set to a CIDR location.</p> <p>A <code>LocationName</code> with an asterisk “*” can be used to create a default CIDR record. <code>CollectionId</code> is still required for default record.</p>
	Healthcheckid interface{} `json:"HealthCheckId,omitempty"`
	Resourcerecords interface{} `json:"ResourceRecords,omitempty"`
	Aliastarget interface{} `json:"AliasTarget,omitempty"`
	Geolocation interface{} `json:"GeoLocation,omitempty"`
}

// GetQueryLoggingConfigRequest represents the GetQueryLoggingConfigRequest schema from the OpenAPI specification
type GetQueryLoggingConfigRequest struct {
}

// DeleteTrafficPolicyInstanceRequest represents the DeleteTrafficPolicyInstanceRequest schema from the OpenAPI specification
type DeleteTrafficPolicyInstanceRequest struct {
}

// CreateTrafficPolicyRequest represents the CreateTrafficPolicyRequest schema from the OpenAPI specification
type CreateTrafficPolicyRequest struct {
	Comment interface{} `json:"Comment,omitempty"`
	Document interface{} `json:"Document"`
	Name interface{} `json:"Name"`
}

// CollectionSummary represents the CollectionSummary schema from the OpenAPI specification
type CollectionSummary struct {
	Arn interface{} `json:"Arn,omitempty"`
	Id interface{} `json:"Id,omitempty"`
	Name interface{} `json:"Name,omitempty"`
	Version interface{} `json:"Version,omitempty"`
}

// GetAccountLimitResponse represents the GetAccountLimitResponse schema from the OpenAPI specification
type GetAccountLimitResponse struct {
	Count interface{} `json:"Count"`
	Limit interface{} `json:"Limit"`
}

// GeoLocation represents the GeoLocation schema from the OpenAPI specification
type GeoLocation struct {
	Continentcode interface{} `json:"ContinentCode,omitempty"`
	Countrycode interface{} `json:"CountryCode,omitempty"`
	Subdivisioncode interface{} `json:"SubdivisionCode,omitempty"`
}

// DeleteCidrCollectionResponse represents the DeleteCidrCollectionResponse schema from the OpenAPI specification
type DeleteCidrCollectionResponse struct {
}

// GetReusableDelegationSetRequest represents the GetReusableDelegationSetRequest schema from the OpenAPI specification
type GetReusableDelegationSetRequest struct {
}

// ListHostedZonesByNameRequest represents the ListHostedZonesByNameRequest schema from the OpenAPI specification
type ListHostedZonesByNameRequest struct {
}

// GetQueryLoggingConfigResponse represents the GetQueryLoggingConfigResponse schema from the OpenAPI specification
type GetQueryLoggingConfigResponse struct {
	Queryloggingconfig interface{} `json:"QueryLoggingConfig"`
}

// DelegationSet represents the DelegationSet schema from the OpenAPI specification
type DelegationSet struct {
	Id interface{} `json:"Id,omitempty"`
	Nameservers interface{} `json:"NameServers"`
	Callerreference interface{} `json:"CallerReference,omitempty"`
}

// ActivateKeySigningKeyRequest represents the ActivateKeySigningKeyRequest schema from the OpenAPI specification
type ActivateKeySigningKeyRequest struct {
}

// EnableHostedZoneDNSSECResponse represents the EnableHostedZoneDNSSECResponse schema from the OpenAPI specification
type EnableHostedZoneDNSSECResponse struct {
	Changeinfo ChangeInfo `json:"ChangeInfo"` // A complex type that describes change information about changes made to your hosted zone.
}

// DeleteQueryLoggingConfigResponse represents the DeleteQueryLoggingConfigResponse schema from the OpenAPI specification
type DeleteQueryLoggingConfigResponse struct {
}

// ChangeBatch represents the ChangeBatch schema from the OpenAPI specification
type ChangeBatch struct {
	Changes interface{} `json:"Changes"`
	Comment interface{} `json:"Comment,omitempty"`
}

// CreateReusableDelegationSetResponse represents the CreateReusableDelegationSetResponse schema from the OpenAPI specification
type CreateReusableDelegationSetResponse struct {
	Delegationset interface{} `json:"DelegationSet"`
}

// DisableHostedZoneDNSSECRequest represents the DisableHostedZoneDNSSECRequest schema from the OpenAPI specification
type DisableHostedZoneDNSSECRequest struct {
}

// AccountLimit represents the AccountLimit schema from the OpenAPI specification
type AccountLimit struct {
	TypeField interface{} `json:"Type"`
	Value interface{} `json:"Value"`
}

// CidrBlockSummary represents the CidrBlockSummary schema from the OpenAPI specification
type CidrBlockSummary struct {
	Locationname interface{} `json:"LocationName,omitempty"`
	Cidrblock interface{} `json:"CidrBlock,omitempty"`
}

// DeleteHostedZoneResponse represents the DeleteHostedZoneResponse schema from the OpenAPI specification
type DeleteHostedZoneResponse struct {
	Changeinfo interface{} `json:"ChangeInfo"`
}

// ListHostedZonesByNameResponse represents the ListHostedZonesByNameResponse schema from the OpenAPI specification
type ListHostedZonesByNameResponse struct {
	Nexthostedzoneid interface{} `json:"NextHostedZoneId,omitempty"`
	Dnsname interface{} `json:"DNSName,omitempty"`
	Hostedzoneid interface{} `json:"HostedZoneId,omitempty"`
	Hostedzones interface{} `json:"HostedZones"`
	Istruncated interface{} `json:"IsTruncated"`
	Maxitems interface{} `json:"MaxItems"`
	Nextdnsname interface{} `json:"NextDNSName,omitempty"`
}

// CloudWatchAlarmConfiguration represents the CloudWatchAlarmConfiguration schema from the OpenAPI specification
type CloudWatchAlarmConfiguration struct {
	Namespace interface{} `json:"Namespace"`
	Period interface{} `json:"Period"`
	Statistic interface{} `json:"Statistic"`
	Threshold interface{} `json:"Threshold"`
	Comparisonoperator interface{} `json:"ComparisonOperator"`
	Dimensions interface{} `json:"Dimensions,omitempty"`
	Evaluationperiods interface{} `json:"EvaluationPeriods"`
	Metricname interface{} `json:"MetricName"`
}

// GetReusableDelegationSetLimitRequest represents the GetReusableDelegationSetLimitRequest schema from the OpenAPI specification
type GetReusableDelegationSetLimitRequest struct {
}

// GetHealthCheckLastFailureReasonResponse represents the GetHealthCheckLastFailureReasonResponse schema from the OpenAPI specification
type GetHealthCheckLastFailureReasonResponse struct {
	Healthcheckobservations interface{} `json:"HealthCheckObservations"`
}

// DeactivateKeySigningKeyResponse represents the DeactivateKeySigningKeyResponse schema from the OpenAPI specification
type DeactivateKeySigningKeyResponse struct {
	Changeinfo ChangeInfo `json:"ChangeInfo"` // A complex type that describes change information about changes made to your hosted zone.
}

// GetAccountLimitRequest represents the GetAccountLimitRequest schema from the OpenAPI specification
type GetAccountLimitRequest struct {
}

// ListTagsForResourceResponse represents the ListTagsForResourceResponse schema from the OpenAPI specification
type ListTagsForResourceResponse struct {
	Resourcetagset interface{} `json:"ResourceTagSet"`
}

// CreateQueryLoggingConfigRequest represents the CreateQueryLoggingConfigRequest schema from the OpenAPI specification
type CreateQueryLoggingConfigRequest struct {
	Cloudwatchlogsloggrouparn interface{} `json:"CloudWatchLogsLogGroupArn"`
	Hostedzoneid interface{} `json:"HostedZoneId"`
}

// GetTrafficPolicyInstanceResponse represents the GetTrafficPolicyInstanceResponse schema from the OpenAPI specification
type GetTrafficPolicyInstanceResponse struct {
	Trafficpolicyinstance interface{} `json:"TrafficPolicyInstance"`
}

// CreateReusableDelegationSetRequest represents the CreateReusableDelegationSetRequest schema from the OpenAPI specification
type CreateReusableDelegationSetRequest struct {
	Callerreference interface{} `json:"CallerReference"`
	Hostedzoneid interface{} `json:"HostedZoneId,omitempty"`
}

// ListTrafficPolicyInstancesByPolicyRequest represents the ListTrafficPolicyInstancesByPolicyRequest schema from the OpenAPI specification
type ListTrafficPolicyInstancesByPolicyRequest struct {
}

// ListHostedZonesByVPCResponse represents the ListHostedZonesByVPCResponse schema from the OpenAPI specification
type ListHostedZonesByVPCResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Hostedzonesummaries interface{} `json:"HostedZoneSummaries"`
	Maxitems interface{} `json:"MaxItems"`
}

// GetReusableDelegationSetLimitResponse represents the GetReusableDelegationSetLimitResponse schema from the OpenAPI specification
type GetReusableDelegationSetLimitResponse struct {
	Limit interface{} `json:"Limit"`
	Count interface{} `json:"Count"`
}

// CreateQueryLoggingConfigResponse represents the CreateQueryLoggingConfigResponse schema from the OpenAPI specification
type CreateQueryLoggingConfigResponse struct {
	Queryloggingconfig interface{} `json:"QueryLoggingConfig"`
}

// ChangeInfo represents the ChangeInfo schema from the OpenAPI specification
type ChangeInfo struct {
	Submittedat interface{} `json:"SubmittedAt"`
	Comment interface{} `json:"Comment,omitempty"`
	Id interface{} `json:"Id"`
	Status interface{} `json:"Status"`
}

// ListCidrCollectionsResponse represents the ListCidrCollectionsResponse schema from the OpenAPI specification
type ListCidrCollectionsResponse struct {
	Cidrcollections interface{} `json:"CidrCollections,omitempty"`
	Nexttoken interface{} `json:"NextToken,omitempty"`
}

// DisassociateVPCFromHostedZoneRequest represents the DisassociateVPCFromHostedZoneRequest schema from the OpenAPI specification
type DisassociateVPCFromHostedZoneRequest struct {
	Comment interface{} `json:"Comment,omitempty"`
	Vpc interface{} `json:"VPC"`
}

// ResourceRecord represents the ResourceRecord schema from the OpenAPI specification
type ResourceRecord struct {
	Value interface{} `json:"Value"`
}

// ListCidrCollectionsRequest represents the ListCidrCollectionsRequest schema from the OpenAPI specification
type ListCidrCollectionsRequest struct {
}

// ListTrafficPolicyInstancesByHostedZoneResponse represents the ListTrafficPolicyInstancesByHostedZoneResponse schema from the OpenAPI specification
type ListTrafficPolicyInstancesByHostedZoneResponse struct {
	Istruncated interface{} `json:"IsTruncated"`
	Maxitems interface{} `json:"MaxItems"`
	Trafficpolicyinstancenamemarker interface{} `json:"TrafficPolicyInstanceNameMarker,omitempty"`
	Trafficpolicyinstancetypemarker interface{} `json:"TrafficPolicyInstanceTypeMarker,omitempty"`
	Trafficpolicyinstances interface{} `json:"TrafficPolicyInstances"`
}

// LinkedService represents the LinkedService schema from the OpenAPI specification
type LinkedService struct {
	Serviceprincipal interface{} `json:"ServicePrincipal,omitempty"`
	Description interface{} `json:"Description,omitempty"`
}

// GetHealthCheckLastFailureReasonRequest represents the GetHealthCheckLastFailureReasonRequest schema from the OpenAPI specification
type GetHealthCheckLastFailureReasonRequest struct {
}

// ListTrafficPolicyInstancesByPolicyResponse represents the ListTrafficPolicyInstancesByPolicyResponse schema from the OpenAPI specification
type ListTrafficPolicyInstancesByPolicyResponse struct {
	Maxitems interface{} `json:"MaxItems"`
	Trafficpolicyinstancenamemarker interface{} `json:"TrafficPolicyInstanceNameMarker,omitempty"`
	Trafficpolicyinstancetypemarker interface{} `json:"TrafficPolicyInstanceTypeMarker,omitempty"`
	Trafficpolicyinstances interface{} `json:"TrafficPolicyInstances"`
	Hostedzoneidmarker interface{} `json:"HostedZoneIdMarker,omitempty"`
	Istruncated interface{} `json:"IsTruncated"`
}

// QueryLoggingConfig represents the QueryLoggingConfig schema from the OpenAPI specification
type QueryLoggingConfig struct {
	Hostedzoneid interface{} `json:"HostedZoneId"`
	Id interface{} `json:"Id"`
	Cloudwatchlogsloggrouparn interface{} `json:"CloudWatchLogsLogGroupArn"`
}

// CreateTrafficPolicyInstanceRequest represents the CreateTrafficPolicyInstanceRequest schema from the OpenAPI specification
type CreateTrafficPolicyInstanceRequest struct {
	Name interface{} `json:"Name"`
	Ttl interface{} `json:"TTL"`
	Trafficpolicyid interface{} `json:"TrafficPolicyId"`
	Trafficpolicyversion interface{} `json:"TrafficPolicyVersion"`
	Hostedzoneid interface{} `json:"HostedZoneId"`
}

// ListVPCAssociationAuthorizationsRequest represents the ListVPCAssociationAuthorizationsRequest schema from the OpenAPI specification
type ListVPCAssociationAuthorizationsRequest struct {
}

// GetHealthCheckRequest represents the GetHealthCheckRequest schema from the OpenAPI specification
type GetHealthCheckRequest struct {
}

// ListTrafficPolicyInstancesRequest represents the ListTrafficPolicyInstancesRequest schema from the OpenAPI specification
type ListTrafficPolicyInstancesRequest struct {
}

// ChangeTagsForResourceResponse represents the ChangeTagsForResourceResponse schema from the OpenAPI specification
type ChangeTagsForResourceResponse struct {
}

// ResourceTagSet represents the ResourceTagSet schema from the OpenAPI specification
type ResourceTagSet struct {
	Resourceid interface{} `json:"ResourceId,omitempty"`
	Resourcetype interface{} `json:"ResourceType,omitempty"`
	Tags interface{} `json:"Tags,omitempty"`
}

// GetHealthCheckResponse represents the GetHealthCheckResponse schema from the OpenAPI specification
type GetHealthCheckResponse struct {
	Healthcheck interface{} `json:"HealthCheck"`
}

// GeoLocationDetails represents the GeoLocationDetails schema from the OpenAPI specification
type GeoLocationDetails struct {
	Subdivisioncode interface{} `json:"SubdivisionCode,omitempty"`
	Subdivisionname interface{} `json:"SubdivisionName,omitempty"`
	Continentcode interface{} `json:"ContinentCode,omitempty"`
	Continentname interface{} `json:"ContinentName,omitempty"`
	Countrycode interface{} `json:"CountryCode,omitempty"`
	Countryname interface{} `json:"CountryName,omitempty"`
}

// CreateHealthCheckResponse represents the CreateHealthCheckResponse schema from the OpenAPI specification
type CreateHealthCheckResponse struct {
	Healthcheck interface{} `json:"HealthCheck"`
}

// TestDNSAnswerRequest represents the TestDNSAnswerRequest schema from the OpenAPI specification
type TestDNSAnswerRequest struct {
}

// AlarmIdentifier represents the AlarmIdentifier schema from the OpenAPI specification
type AlarmIdentifier struct {
	Name interface{} `json:"Name"`
	Region interface{} `json:"Region"`
}

// DeleteHealthCheckResponse represents the DeleteHealthCheckResponse schema from the OpenAPI specification
type DeleteHealthCheckResponse struct {
}

// ListResourceRecordSetsRequest represents the ListResourceRecordSetsRequest schema from the OpenAPI specification
type ListResourceRecordSetsRequest struct {
}

// DeleteTrafficPolicyInstanceResponse represents the DeleteTrafficPolicyInstanceResponse schema from the OpenAPI specification
type DeleteTrafficPolicyInstanceResponse struct {
}

// TrafficPolicy represents the TrafficPolicy schema from the OpenAPI specification
type TrafficPolicy struct {
	TypeField interface{} `json:"Type"`
	Version interface{} `json:"Version"`
	Comment interface{} `json:"Comment,omitempty"`
	Document interface{} `json:"Document"`
	Id interface{} `json:"Id"`
	Name interface{} `json:"Name"`
}

// CreateTrafficPolicyVersionResponse represents the CreateTrafficPolicyVersionResponse schema from the OpenAPI specification
type CreateTrafficPolicyVersionResponse struct {
	Trafficpolicy interface{} `json:"TrafficPolicy"`
}

// ListHostedZonesResponse represents the ListHostedZonesResponse schema from the OpenAPI specification
type ListHostedZonesResponse struct {
	Hostedzones interface{} `json:"HostedZones"`
	Istruncated interface{} `json:"IsTruncated"`
	Marker interface{} `json:"Marker"`
	Maxitems interface{} `json:"MaxItems"`
	Nextmarker interface{} `json:"NextMarker,omitempty"`
}

// ActivateKeySigningKeyResponse represents the ActivateKeySigningKeyResponse schema from the OpenAPI specification
type ActivateKeySigningKeyResponse struct {
	Changeinfo ChangeInfo `json:"ChangeInfo"` // A complex type that describes change information about changes made to your hosted zone.
}

// DeleteTrafficPolicyRequest represents the DeleteTrafficPolicyRequest schema from the OpenAPI specification
type DeleteTrafficPolicyRequest struct {
}

// ListCidrLocationsResponse represents the ListCidrLocationsResponse schema from the OpenAPI specification
type ListCidrLocationsResponse struct {
	Nexttoken interface{} `json:"NextToken,omitempty"`
	Cidrlocations interface{} `json:"CidrLocations,omitempty"`
}

// GetTrafficPolicyInstanceRequest represents the GetTrafficPolicyInstanceRequest schema from the OpenAPI specification
type GetTrafficPolicyInstanceRequest struct {
}

// ListTagsForResourceRequest represents the ListTagsForResourceRequest schema from the OpenAPI specification
type ListTagsForResourceRequest struct {
}

// ListHostedZonesByVPCRequest represents the ListHostedZonesByVPCRequest schema from the OpenAPI specification
type ListHostedZonesByVPCRequest struct {
}

// HostedZone represents the HostedZone schema from the OpenAPI specification
type HostedZone struct {
	Config interface{} `json:"Config,omitempty"`
	Id interface{} `json:"Id"`
	Linkedservice interface{} `json:"LinkedService,omitempty"`
	Name interface{} `json:"Name"`
	Resourcerecordsetcount interface{} `json:"ResourceRecordSetCount,omitempty"`
	Callerreference interface{} `json:"CallerReference"`
}

// DeleteVPCAssociationAuthorizationRequest represents the DeleteVPCAssociationAuthorizationRequest schema from the OpenAPI specification
type DeleteVPCAssociationAuthorizationRequest struct {
	Vpc interface{} `json:"VPC"`
}

// DisassociateVPCFromHostedZoneResponse represents the DisassociateVPCFromHostedZoneResponse schema from the OpenAPI specification
type DisassociateVPCFromHostedZoneResponse struct {
	Changeinfo interface{} `json:"ChangeInfo"`
}

// HealthCheckObservation represents the HealthCheckObservation schema from the OpenAPI specification
type HealthCheckObservation struct {
	Ipaddress interface{} `json:"IPAddress,omitempty"`
	Region interface{} `json:"Region,omitempty"`
	Statusreport interface{} `json:"StatusReport,omitempty"`
}

// ChangeResourceRecordSetsRequest represents the ChangeResourceRecordSetsRequest schema from the OpenAPI specification
type ChangeResourceRecordSetsRequest struct {
	Changebatch interface{} `json:"ChangeBatch"`
}

// DeleteKeySigningKeyResponse represents the DeleteKeySigningKeyResponse schema from the OpenAPI specification
type DeleteKeySigningKeyResponse struct {
	Changeinfo ChangeInfo `json:"ChangeInfo"` // A complex type that describes change information about changes made to your hosted zone.
}

// CreateTrafficPolicyResponse represents the CreateTrafficPolicyResponse schema from the OpenAPI specification
type CreateTrafficPolicyResponse struct {
	Trafficpolicy interface{} `json:"TrafficPolicy"`
}

// LocationSummary represents the LocationSummary schema from the OpenAPI specification
type LocationSummary struct {
	Locationname interface{} `json:"LocationName,omitempty"`
}

// ListQueryLoggingConfigsRequest represents the ListQueryLoggingConfigsRequest schema from the OpenAPI specification
type ListQueryLoggingConfigsRequest struct {
}

// ListGeoLocationsResponse represents the ListGeoLocationsResponse schema from the OpenAPI specification
type ListGeoLocationsResponse struct {
	Geolocationdetailslist interface{} `json:"GeoLocationDetailsList"`
	Istruncated interface{} `json:"IsTruncated"`
	Maxitems interface{} `json:"MaxItems"`
	Nextcontinentcode interface{} `json:"NextContinentCode,omitempty"`
	Nextcountrycode interface{} `json:"NextCountryCode,omitempty"`
	Nextsubdivisioncode interface{} `json:"NextSubdivisionCode,omitempty"`
}

// CreateTrafficPolicyVersionRequest represents the CreateTrafficPolicyVersionRequest schema from the OpenAPI specification
type CreateTrafficPolicyVersionRequest struct {
	Comment interface{} `json:"Comment,omitempty"`
	Document interface{} `json:"Document"`
}

// ListHealthChecksRequest represents the ListHealthChecksRequest schema from the OpenAPI specification
type ListHealthChecksRequest struct {
}

// EnableHostedZoneDNSSECRequest represents the EnableHostedZoneDNSSECRequest schema from the OpenAPI specification
type EnableHostedZoneDNSSECRequest struct {
}

// GetGeoLocationResponse represents the GetGeoLocationResponse schema from the OpenAPI specification
type GetGeoLocationResponse struct {
	Geolocationdetails interface{} `json:"GeoLocationDetails"`
}

// ListHostedZonesRequest represents the ListHostedZonesRequest schema from the OpenAPI specification
type ListHostedZonesRequest struct {
}
