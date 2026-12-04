package v7_test

import (
	"code.cloudfoundry.org/cli/v9/actor/v7action"
	"code.cloudfoundry.org/cli/v9/api/cloudcontroller/ccerror"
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

var _ = Describe("Service Account Prefix Command", func() {
	var cmd SetOrgServiceAccountPrefixCommand
	var actor *v7fakes.FakeActor
	var shared *commandfakes.FakeSharedActor
	var testUI *ui.UI
	BeforeEach(func() {
		actor = new(v7fakes.FakeActor)
		shared = new(commandfakes.FakeSharedActor)
		actor.GetCurrentUserReturns(configv3.User{Name: "admin"}, nil)
		testUI = ui.NewTestUI(nil, NewBuffer(), NewBuffer())
		cmd = SetOrgServiceAccountPrefixCommand{BaseCommand: BaseCommand{Actor: actor, SharedActor: shared, Config: new(commandfakes.FakeConfig), UI: testUI}}
		cmd.RequiredArgs.Organization, cmd.RequiredArgs.Prefix = "acme", "acme-payments"
	})
	It("allocates for an explicit org without a target and explains permanence", func() {
		actor.SetOrganizationServiceAccountPrefixByNameReturns(v7action.Warnings{"warning"}, nil)
		Expect(cmd.Execute(nil)).To(Succeed())
		Expect(shared.CheckTargetCallCount()).To(Equal(1))
		orgTarget, spaceTarget := shared.CheckTargetArgsForCall(0)
		Expect(orgTarget).To(BeFalse())
		Expect(spaceTarget).To(BeFalse())
		org, prefix := actor.SetOrganizationServiceAccountPrefixByNameArgsForCall(0)
		Expect(org).To(Equal("acme"))
		Expect(prefix).To(Equal("acme-payments"))
		Expect(testUI.Out).To(Say("cannot be renamed, cleared or reassigned"))
		Expect(testUI.Out).To(Say("OK"))
		Expect(testUI.Err).To(Say("warning"))
	})
	It("propagates allocation rejection without success", func() {
		actor.SetOrganizationServiceAccountPrefixByNameReturns(v7action.Warnings{"warning"}, errors.New("prefix reserved"))
		Expect(cmd.Execute(nil)).To(MatchError("prefix reserved"))
		Expect(testUI.Out).NotTo(Say("OK"))
		Expect(testUI.Err).To(Say("warning"))
	})
	It("requires login before allocating", func() {
		shared.CheckTargetReturns(errors.New("not logged in"))
		Expect(cmd.Execute(nil)).To(MatchError("not logged in"))
		Expect(actor.SetOrganizationServiceAccountPrefixByNameCallCount()).To(BeZero())
	})
	It("creates an org with its prefix without a follow-up PATCH", func() {
		create := CreateOrgCommand{BaseCommand: cmd.BaseCommand, ServiceAccountPrefix: "acme-payments"}
		create.RequiredArgs.Organization = "acme"
		Expect(create.Execute(nil)).To(Succeed())
		Expect(actor.CreateOrganizationWithServiceAccountPrefixCallCount()).To(Equal(1))
		name, prefix := actor.CreateOrganizationWithServiceAccountPrefixArgsForCall(0)
		Expect(name).To(Equal("acme"))
		Expect(prefix).To(Equal("acme-payments"))
		Expect(actor.CreateOrganizationCallCount()).To(BeZero())
		Expect(actor.SetOrganizationServiceAccountPrefixByNameCallCount()).To(BeZero())
	})
	It("shows an allocated prefix in org detail", func() {
		actor.GetOrganizationSummaryByNameReturns(v7action.OrganizationSummary{Organization: resources.Organization{Name: "acme", ServiceAccountPrefix: "acme-payments"}}, nil, nil)
		show := OrgCommand{BaseCommand: cmd.BaseCommand}
		show.RequiredArgs.Organization = "acme"
		Expect(show.Execute(nil)).To(Succeed())
		Expect(testUI.Out).To(Say("service account prefix:.*acme-payments"))
	})
	It("does not report successful allocation when the org name already exists", func() {
		denied := ccerror.OrganizationNameTakenError{}
		actor.CreateOrganizationWithServiceAccountPrefixReturns(resources.Organization{}, nil, denied)
		create := CreateOrgCommand{BaseCommand: cmd.BaseCommand, ServiceAccountPrefix: "acme-payments"}
		create.RequiredArgs.Organization = "acme"
		Expect(create.Execute(nil)).To(MatchError(denied))
		Expect(testUI.Out).NotTo(Say("OK"))
	})
})
