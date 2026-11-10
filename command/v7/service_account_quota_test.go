package v7_test

import (
	"code.cloudfoundry.org/cli/v9/actor/v7action"
	"code.cloudfoundry.org/cli/v9/command/commandfakes"
	"code.cloudfoundry.org/cli/v9/command/flag"
	. "code.cloudfoundry.org/cli/v9/command/v7"
	"code.cloudfoundry.org/cli/v9/command/v7/v7fakes"
	"code.cloudfoundry.org/cli/v9/resources"
	"code.cloudfoundry.org/cli/v9/types"
	"code.cloudfoundry.org/cli/v9/util/ui"
	"encoding/json"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
)

var _ = Describe("Service Account Quota Commands", func() {
	var base BaseCommand
	var actor *v7fakes.FakeActor
	var testUI *ui.UI
	BeforeEach(func() {
		actor = new(v7fakes.FakeActor)
		testUI = ui.NewTestUI(nil, NewBuffer(), NewBuffer())
		base = BaseCommand{Actor: actor, Config: new(commandfakes.FakeConfig), SharedActor: new(commandfakes.FakeSharedActor), UI: testUI}
	})
	DescribeTable("passes explicit account limits to create/update", func(update bool, value int) {
		var limits v7action.QuotaLimits
		if update {
			cmd := UpdateOrgQuotaCommand{BaseCommand: base, TotalServiceAccounts: flag.IntegerLimit{IsSet: true, Value: value}}
			Expect(cmd.Execute(nil)).To(Succeed())
			_, _, limits = actor.UpdateOrganizationQuotaArgsForCall(0)
		} else {
			cmd := CreateOrgQuotaCommand{BaseCommand: base, TotalServiceAccounts: flag.IntegerLimit{IsSet: true, Value: value}}
			Expect(cmd.Execute(nil)).To(Succeed())
			_, limits = actor.CreateOrganizationQuotaArgsForCall(0)
		}
		Expect(limits.TotalServiceAccounts).To(Equal(&types.NullInt{IsSet: true, Value: value}))
	}, Entry("create zero", false, 0), Entry("create unlimited", false, -1), Entry("update finite", true, 7), Entry("update unlimited", true, -1))
	DescribeTable("displays finite and unlimited account quotas", func(limit *types.NullInt, expected string) {
		var quota resources.OrganizationQuota
		Expect(json.Unmarshal([]byte(`{"apps":{},"routes":{},"services":{"paid_services_allowed":false}}`), &quota)).To(Succeed())
		quota.ServiceAccounts = &resources.ServiceAccountLimit{TotalServiceAccounts: limit}
		actor.GetOrganizationQuotaByNameReturns(quota, nil, nil)
		cmd := OrgQuotaCommand{BaseCommand: base}
		Expect(cmd.Execute(nil)).To(Succeed())
		Expect(testUI.Out).To(Say("service accounts:"))
		Expect(testUI.Out).To(Say(expected))
	}, Entry("finite", &types.NullInt{IsSet: true, Value: 7}, "7"), Entry("unlimited", (*types.NullInt)(nil), "unlimited"))
})
