package ccversion

const (
	MinSupportedV2ClientVersion = "2.128.0"
	MinSupportedClientVersionV8 = "3.99.0"

	MinVersionUpdateServiceNameWhenPlanNotVisibleV2  = "2.131.0"
	MinVersionUpdateServiceInstanceMaintenanceInfoV2 = "2.135.0"
	MinVersionMaintenanceInfoInSummaryV2             = "2.138.0"

	MinVersionCreateServiceBrokerV3            = "3.72.0"
	MinVersionCreateSpaceScopedServiceBrokerV3 = "3.75.0"

	MinVersionHTTP2RoutingV3   = "3.104.0"
	MinVersionSpaceSupporterV3 = "3.104.0"

	MinVersionLogRateLimitingV3 = "3.124.0" // TODO: update this when we have a CAPI release

	MinVersionCNB                     = "3.168.0"
	MinVersionBuildpackLifecycleQuery = "3.194.0"

	MinVersionPerRouteOpts = "3.183.0"

	MinVersionCanarySteps = "3.189.0"

	MinVersionServiceBindingStrategy = "3.205.0"

	MinVersionEmbeddedProcessInstances = "3.211.0"

	MinVersionUpdateStack = "3.211.0"

	// MinVersionStackDefault is the CC API version that introduces the
	// "default" field on the stack resource, as shipped in capi-release 1.145.0.
	MinVersionStackDefault = "3.132.0"

	// MinVersionRoutePolicies is the CC API version that introduces
	// /v3/route_policies and the enforce_route_policies / route_policies_scope
	// domain fields (RFC0055 Identity-Aware Routing), as shipped in
	// capi-release 1.239.0.
	MinVersionRoutePolicies = "3.224.0"
)
