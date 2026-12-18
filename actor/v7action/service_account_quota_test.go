package v7action_test

import (
	. "code.cloudfoundry.org/cli/v9/actor/v7action"
	"code.cloudfoundry.org/cli/v9/actor/v7action/v7actionfakes"
	"code.cloudfoundry.org/cli/v9/api/cloudcontroller/ccv3"
	"code.cloudfoundry.org/cli/v9/resources"
	"code.cloudfoundry.org/cli/v9/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Service Account Quota Actions", func() {
	DescribeTable("sets finite, zero and unlimited account limits on create and update", func(update bool, limit int) {
		client := new(v7actionfakes.FakeCloudControllerClient)
		actor := NewActor(client, nil, nil, nil, nil, nil)
		client.GetOrganizationQuotasReturns([]resources.OrganizationQuota{{Quota: resources.Quota{GUID: "quota-guid", Name: "quota"}}}, ccv3.Warnings{}, nil)
		limits := QuotaLimits{TotalServiceAccounts: &types.NullInt{IsSet: true, Value: limit}}
		var quota resources.OrganizationQuota
		if update {
			_, err := actor.UpdateOrganizationQuota("quota", "", limits)
			Expect(err).NotTo(HaveOccurred())
			quota = client.UpdateOrganizationQuotaArgsForCall(0)
		} else {
			_, err := actor.CreateOrganizationQuota("quota", limits)
			Expect(err).NotTo(HaveOccurred())
			quota = client.CreateOrganizationQuotaArgsForCall(0)
		}
		Expect(quota.ServiceAccounts).NotTo(BeNil())
		if limit == -1 {
			Expect(quota.ServiceAccounts.TotalServiceAccounts.IsSet).To(BeFalse())
		} else {
			Expect(quota.ServiceAccounts.TotalServiceAccounts).To(Equal(&types.NullInt{IsSet: true, Value: limit}))
		}
	}, Entry("create finite", false, 12), Entry("create zero", false, 0), Entry("create unlimited", false, -1), Entry("update finite", true, 12), Entry("update zero", true, 0), Entry("update unlimited", true, -1))
})
