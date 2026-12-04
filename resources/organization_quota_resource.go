package resources

import "code.cloudfoundry.org/cli/v9/types"

// OrganizationQuota represents a Cloud Controller organization quota.
type OrganizationQuota struct {
	Quota
	ServiceAccounts *ServiceAccountLimit `json:"service_accounts,omitempty"`
}

type ServiceAccountLimit struct {
	TotalServiceAccounts *types.NullInt `json:"total_service_accounts"`
}
