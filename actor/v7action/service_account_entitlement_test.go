package v7action_test

import (
	. "code.cloudfoundry.org/cli/v9/actor/v7action"
	"code.cloudfoundry.org/cli/v9/actor/v7action/v7actionfakes"
	"code.cloudfoundry.org/cli/v9/api/cloudcontroller/ccv3"
	"code.cloudfoundry.org/cli/v9/resources"
	"errors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Service Account Entitlement Actions", func() {
	var actor *Actor
	var client *v7actionfakes.FakeCloudControllerClient
	BeforeEach(func() {
		client = new(v7actionfakes.FakeCloudControllerClient)
		actor = NewActor(client, nil, nil, nil, nil, nil)
		client.GetServiceAccountsReturns([]resources.ServiceAccount{{GUID: "account-guid"}}, ccv3.Warnings{"lookup warning"}, nil)
		client.GetServiceAccountReturns(resources.ServiceAccount{GUID: "account-guid"}, ccv3.Warnings{"detail warning"}, nil)
		client.GetSpacesReturns([]resources.Space{{GUID: "space-guid"}}, ccv3.IncludedResources{}, ccv3.Warnings{"space warning"}, nil)
		client.UpdateServiceAccountSpaceEntitlementReturns(ccv3.Warnings{"mutation warning"}, nil)
	})
	DescribeTable("resolves both names in the same organization", func(entitled bool) {
		warnings, err := actor.SetServiceAccountSpaceEntitlement("worker", "destination", "org-guid", entitled)
		Expect(err).NotTo(HaveOccurred())
		Expect(warnings).To(Equal(Warnings{"lookup warning", "detail warning", "space warning", "mutation warning"}))
		Expect(client.GetServiceAccountsArgsForCall(0)).To(ContainElement(ccv3.Query{Key: ccv3.OrganizationGUIDFilter, Values: []string{"org-guid"}}))
		Expect(client.GetSpacesArgsForCall(0)).To(ContainElements(ccv3.Query{Key: ccv3.OrganizationGUIDFilter, Values: []string{"org-guid"}}, ccv3.Query{Key: ccv3.NameFilter, Values: []string{"destination"}}))
		account, space, enabled := client.UpdateServiceAccountSpaceEntitlementArgsForCall(0)
		Expect(account).To(Equal("account-guid"))
		Expect(space).To(Equal("space-guid"))
		Expect(enabled).To(Equal(entitled))
	}, Entry("entitle", true), Entry("unentitle", false))
	DescribeTable("stops on lookup failure and propagates CAPI permission or in-use failures", func(stage string) {
		switch stage {
		case "account":
			client.GetServiceAccountsReturns(nil, ccv3.Warnings{"warning"}, errors.New("denied"))
		case "space":
			client.GetSpacesReturns(nil, ccv3.IncludedResources{}, ccv3.Warnings{"warning"}, errors.New("denied"))
		case "mutation":
			client.UpdateServiceAccountSpaceEntitlementReturns(ccv3.Warnings{"warning"}, errors.New("denied"))
		}
		warnings, err := actor.SetServiceAccountSpaceEntitlement("worker", "destination", "org-guid", false)
		Expect(err).To(MatchError("denied"))
		Expect(warnings).To(ContainElement("warning"))
		if stage != "mutation" {
			Expect(client.UpdateServiceAccountSpaceEntitlementCallCount()).To(BeZero())
		}
	}, Entry("account", "account"), Entry("space", "space"), Entry("mutation", "mutation"))
})
