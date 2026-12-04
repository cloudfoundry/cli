package v7_test

import (
	"code.cloudfoundry.org/cli/v9/actor/v7action"
	"code.cloudfoundry.org/cli/v9/command/commandfakes"
	. "code.cloudfoundry.org/cli/v9/command/v7"
	"code.cloudfoundry.org/cli/v9/command/v7/v7fakes"
	"code.cloudfoundry.org/cli/v9/resources"
	"code.cloudfoundry.org/cli/v9/util/configv3"
	"code.cloudfoundry.org/cli/v9/util/ui"
	"errors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
)

var _ = Describe("Service Account Route Policy Commands", func() {
	var base BaseCommand
	var actor *v7fakes.FakeActor
	var testUI *ui.UI
	BeforeEach(func() {
		actor = new(v7fakes.FakeActor)
		config := new(commandfakes.FakeConfig)
		config.APIVersionReturns("3.999.0")
		config.TargetedOrganizationReturns(configv3.Organization{GUID: "org-guid", Name: "acme"})
		actor.GetServiceAccountByNameAndOrganizationReturns(resources.ServiceAccount{ClientID: "cf:service-account:acme-payments:worker"}, v7action.Warnings{"lookup warning"}, nil)
		testUI = ui.NewTestUI(nil, NewBuffer(), NewBuffer())
		base = BaseCommand{Actor: actor, Config: config, UI: testUI, SharedActor: new(commandfakes.FakeSharedActor)}
	})
	run := func(remove bool, flags RoutePolicySourceFlags) error {
		if remove {
			cmd := RemoveRoutePolicyCommand{BaseCommand: base, Hostname: "invoices", Force: true, RoutePolicySourceFlags: flags}
			cmd.RequiredArgs.Domain = "apps.identity"
			return cmd.Execute(nil)
		}
		cmd := AddRoutePolicyCommand{BaseCommand: base, Hostname: "invoices", RoutePolicySourceFlags: flags}
		cmd.RequiredArgs.Domain = "apps.identity"
		return cmd.Execute(nil)
	}
	DescribeTable("resolves the account in the targeted org for adding and removing policies", func(remove bool) {
		Expect(run(remove, RoutePolicySourceFlags{SourceServiceAccount: "worker"})).To(Succeed())
		name, org := actor.GetServiceAccountByNameAndOrganizationArgsForCall(0)
		Expect(name).To(Equal("worker"))
		Expect(org).To(Equal("org-guid"))
		var source string
		if remove {
			_, source, _, _ = actor.DeleteRoutePolicyBySourceArgsForCall(0)
		} else {
			_, source, _, _ = actor.AddRoutePolicyArgsForCall(0)
		}
		Expect(source).To(Equal("cf:svc:acme-payments:worker"))
		Expect(testUI.Err).To(Say("lookup warning"))
	}, Entry("add", false), Entry("remove", true))
	It("accepts canonical qualified raw account sources", func() {
		Expect(run(false, RoutePolicySourceFlags{Source: "cf:svc:acme-payments:worker"})).To(Succeed())
	})
	DescribeTable("rejects malformed or legacy raw account sources", func(source string) {
		Expect(run(false, RoutePolicySourceFlags{Source: source})).NotTo(Succeed())
		Expect(actor.AddRoutePolicyCallCount()).To(BeZero())
	}, Entry("missing prefix", "cf:svc:worker"), Entry("invalid label", "cf:svc:UPPER:worker"), Entry("extra component", "cf:svc:acme:worker:extra"))
	It("propagates account lookup failures before adding a policy", func() {
		actor.GetServiceAccountByNameAndOrganizationReturns(resources.ServiceAccount{}, v7action.Warnings{"warning"}, errors.New("not visible"))
		Expect(run(false, RoutePolicySourceFlags{SourceServiceAccount: "worker"})).To(MatchError("not visible"))
		Expect(actor.AddRoutePolicyCallCount()).To(BeZero())
		Expect(testUI.Err).To(Say("warning"))
	})
	DescribeTable("rejects legacy or malformed resolved account identities", func(clientID string) {
		actor.GetServiceAccountByNameAndOrganizationReturns(resources.ServiceAccount{ClientID: clientID}, nil, nil)
		Expect(run(false, RoutePolicySourceFlags{SourceServiceAccount: "worker"})).NotTo(Succeed())
		Expect(actor.AddRoutePolicyCallCount()).To(BeZero())
	}, Entry("legacy", "cf:service-account:worker"), Entry("missing", ""), Entry("malformed", "cf:service-account:UPPER:worker"))
	DescribeTable("rejects account source combinations before any lookup", func(flags RoutePolicySourceFlags) {
		flags.SourceServiceAccount = "worker"
		Expect(run(false, flags)).NotTo(Succeed())
		Expect(actor.GetServiceAccountByNameAndOrganizationCallCount()).To(BeZero())
		Expect(actor.AddRoutePolicyCallCount()).To(BeZero())
	}, Entry("app", RoutePolicySourceFlags{SourceApp: "app"}), Entry("space", RoutePolicySourceFlags{SourceSpace: "space"}), Entry("org", RoutePolicySourceFlags{SourceOrg: "other"}), Entry("any", RoutePolicySourceFlags{SourceAny: true}), Entry("raw", RoutePolicySourceFlags{Source: "cf:any"}))
})
