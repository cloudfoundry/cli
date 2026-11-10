package v7_test

import (
	"code.cloudfoundry.org/cli/v9/actor/v7action"
	"code.cloudfoundry.org/cli/v9/command/commandfakes"
	. "code.cloudfoundry.org/cli/v9/command/v7"
	"code.cloudfoundry.org/cli/v9/command/v7/v7fakes"
	"code.cloudfoundry.org/cli/v9/util/configv3"
	"code.cloudfoundry.org/cli/v9/util/ui"
	"errors"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
)

var _ = Describe("Service Account Entitlement Commands", func() {
	var base BaseCommand
	var actor *v7fakes.FakeActor
	var shared *commandfakes.FakeSharedActor
	var testUI *ui.UI
	BeforeEach(func() {
		actor = new(v7fakes.FakeActor)
		shared = new(commandfakes.FakeSharedActor)
		config := new(commandfakes.FakeConfig)
		config.TargetedOrganizationReturns(configv3.Organization{GUID: "org-guid", Name: "acme"})
		actor.GetCurrentUserReturns(configv3.User{Name: "developer"}, nil)
		testUI = ui.NewTestUI(nil, NewBuffer(), NewBuffer())
		base = BaseCommand{Actor: actor, SharedActor: shared, Config: config, UI: testUI}
	})
	run := func(entitled bool) error {
		if entitled {
			cmd := EntitleServiceAccountCommand{BaseCommand: base}
			cmd.RequiredArgs.Name, cmd.RequiredArgs.Space = "worker", "destination"
			return cmd.Execute(nil)
		}
		cmd := UnentitleServiceAccountCommand{BaseCommand: base}
		cmd.RequiredArgs.Name, cmd.RequiredArgs.Space = "worker", "destination"
		return cmd.Execute(nil)
	}
	DescribeTable("uses an org target and explains shared grants", func(entitled bool) {
		actor.SetServiceAccountSpaceEntitlementReturns(v7action.Warnings{"warning"}, nil)
		Expect(run(entitled)).To(Succeed())
		Expect(shared.CheckTargetCallCount()).To(Equal(1))
		org, space := shared.CheckTargetArgsForCall(0)
		Expect(org).To(BeTrue())
		Expect(space).To(BeFalse())
		name, destination, guid, value := actor.SetServiceAccountSpaceEntitlementArgsForCall(0)
		Expect(name).To(Equal("worker"))
		Expect(destination).To(Equal("destination"))
		Expect(guid).To(Equal("org-guid"))
		Expect(value).To(Equal(entitled))
		Expect(testUI.Out).To(Say("OK"))
		Expect(testUI.Err).To(Say("warning"))
		if entitled {
			Expect(testUI.Out).To(Say("every app using the account, in every entitled space"))
		}
	}, Entry("entitle", true), Entry("unentitle", false))
	It("preserves denial warnings without printing success", func() {
		actor.SetServiceAccountSpaceEntitlementReturns(v7action.Warnings{"warning"}, errors.New("in use"))
		Expect(run(false)).To(MatchError("in use"))
		Expect(testUI.Out).NotTo(Say("OK"))
		Expect(testUI.Err).To(Say("warning"))
	})
	It("stops on a missing org target", func() {
		shared.CheckTargetReturns(errors.New("no org"))
		Expect(run(true)).To(MatchError("no org"))
		Expect(actor.SetServiceAccountSpaceEntitlementCallCount()).To(BeZero())
	})
})
