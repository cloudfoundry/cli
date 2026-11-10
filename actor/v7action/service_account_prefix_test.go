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

var _ = Describe("Service Account Prefix Actions", func() {
	var actor *Actor
	var client *v7actionfakes.FakeCloudControllerClient
	BeforeEach(func() {
		client = new(v7actionfakes.FakeCloudControllerClient)
		actor = NewActor(client, nil, nil, nil, nil, nil)
		client.GetOrganizationsReturns([]resources.Organization{{GUID: "org-guid", Name: "acme"}}, ccv3.Warnings{"lookup warning"}, nil)
		client.SetOrganizationServiceAccountPrefixReturns(resources.Organization{}, ccv3.Warnings{"mutation warning"}, nil)
	})
	It("allocates against the named organization and preserves warnings", func() {
		warnings, err := actor.SetOrganizationServiceAccountPrefixByName("acme", "acme-payments")
		Expect(err).NotTo(HaveOccurred())
		Expect(warnings).To(Equal(Warnings{"lookup warning", "mutation warning"}))
		Expect(client.GetOrganizationsArgsForCall(0)).To(ContainElement(ccv3.Query{Key: ccv3.NameFilter, Values: []string{"acme"}}))
		org, prefix := client.SetOrganizationServiceAccountPrefixArgsForCall(0)
		Expect(org).To(Equal("org-guid"))
		Expect(prefix).To(Equal("acme-payments"))
	})
	It("stops on an org lookup failure", func() {
		client.GetOrganizationsReturns(nil, ccv3.Warnings{"warning"}, errors.New("lookup denied"))
		warnings, err := actor.SetOrganizationServiceAccountPrefixByName("acme", "prefix")
		Expect(err).To(MatchError("lookup denied"))
		Expect(warnings).To(ConsistOf("warning"))
		Expect(client.SetOrganizationServiceAccountPrefixCallCount()).To(BeZero())
	})
	It("preserves immutable-prefix rejection", func() {
		client.SetOrganizationServiceAccountPrefixReturns(resources.Organization{}, ccv3.Warnings{"warning"}, errors.New("immutable"))
		warnings, err := actor.SetOrganizationServiceAccountPrefixByName("acme", "other-prefix")
		Expect(err).To(MatchError("immutable"))
		Expect(warnings).To(ContainElement("warning"))
	})
})
