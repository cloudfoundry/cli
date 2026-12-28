package v7_test

import (
	"errors"

	"code.cloudfoundry.org/cli/v9/actor/actionerror"
	"code.cloudfoundry.org/cli/v9/actor/v7action"
	"code.cloudfoundry.org/cli/v9/api/cloudcontroller/ccversion"
	"code.cloudfoundry.org/cli/v9/command/commandfakes"
	. "code.cloudfoundry.org/cli/v9/command/v7"
	"code.cloudfoundry.org/cli/v9/command/v7/v7fakes"
	"code.cloudfoundry.org/cli/v9/resources"
	"code.cloudfoundry.org/cli/v9/util/configv3"
	"code.cloudfoundry.org/cli/v9/util/ui"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
)

var _ = Describe("stacks Command", func() {
	var (
		cmd             StacksCommand
		testUI          *ui.UI
		fakeConfig      *commandfakes.FakeConfig
		fakeSharedActor *commandfakes.FakeSharedActor
		fakeActor       *v7fakes.FakeActor
		executeErr      error
		args            []string
		binaryName      string
	)

	const tableHeaders = `name\s+description`

	JustBeforeEach(func() {
		executeErr = cmd.Execute(args)
	})

	BeforeEach(func() {
		testUI = ui.NewTestUI(nil, NewBuffer(), NewBuffer())
		fakeConfig = new(commandfakes.FakeConfig)
		fakeSharedActor = new(commandfakes.FakeSharedActor)
		fakeActor = new(v7fakes.FakeActor)
		args = nil

		cmd = StacksCommand{
			BaseCommand: BaseCommand{
				UI:          testUI,
				Config:      fakeConfig,
				SharedActor: fakeSharedActor,
				Actor:       fakeActor,
			},
		}

		binaryName = "faceman"
		fakeConfig.BinaryNameReturns(binaryName)
	})

	Context("When the environment is not setup correctly", func() {
		When("checking target fails", func() {
			BeforeEach(func() {
				fakeSharedActor.CheckTargetReturns(actionerror.NotLoggedInError{BinaryName: binaryName})
			})

			It("returns an error", func() {
				Expect(executeErr).To(MatchError(actionerror.NotLoggedInError{BinaryName: binaryName}))

				Expect(fakeSharedActor.CheckTargetCallCount()).To(Equal(1))
				checkTargetedOrg, checkTargetedSpace := fakeSharedActor.CheckTargetArgsForCall(0)
				Expect(checkTargetedOrg).To(BeFalse())
				Expect(checkTargetedSpace).To(BeFalse())
			})
		})
	})

	Context("When the environment is setup correctly", func() {
		BeforeEach(func() {
			fakeActor.GetCurrentUserReturns(configv3.User{Name: "banana"}, nil)
		})

		When("StacksActor returns an error", func() {
			var expectedErr error

			BeforeEach(func() {
				warnings := v7action.Warnings{"warning-1", "warning-2"}
				expectedErr = errors.New("some-error")
				fakeActor.GetStacksReturns(nil, warnings, expectedErr)
			})

			It("prints that error with warnings", func() {
				Expect(executeErr).To(Equal(expectedErr))

				Expect(testUI.Err).To(Say("warning-1"))
				Expect(testUI.Err).To(Say("warning-2"))
				Expect(testUI.Out).ToNot(Say(tableHeaders))
			})
		})

		When("StacksActor does not return an error", func() {
			Context("when stacks do not have state", func() {
				BeforeEach(func() {
					stacks := []resources.Stack{
						{Name: "Stack2", Description: "desc2"},
						{Name: "stack1", Description: "desc1"},
					}
					fakeActor.GetStacksReturns(stacks, v7action.Warnings{"warning-1", "warning-2"}, nil)
				})

				When("the --labels flag is given", func() {
					labelsFlagValue := "some-label-selector"
					BeforeEach(func() {
						cmd.Labels = labelsFlagValue
					})
					It("passes the label selector to GetStacks", func() {
						labelSelector := fakeActor.GetStacksArgsForCall(0)
						Expect(labelSelector).To(Equal(labelsFlagValue))
					})
				})

				It("prints warnings", func() {
					Expect(testUI.Err).To(Say(`warning-1`))
					Expect(testUI.Err).To(Say(`warning-2`))
				})

				It("prints the list of stacks in alphabetical order without state column", func() {
					Expect(testUI.Out).To(Say(tableHeaders))
					Expect(testUI.Out).To(Say(`stack1\s+desc1`))
					Expect(testUI.Out).To(Say(`Stack2\s+desc2`))
					Expect(testUI.Out).ToNot(Say(`state`))
				})

				It("prints the flavor text", func() {
					Expect(testUI.Out).To(Say("Getting stacks as banana\\.\\.\\."))
				})
			})

			Context("when the API supports the default flag", func() {
				BeforeEach(func() {
					fakeConfig.APIVersionReturns(ccversion.MinVersionStackDefault)
					stacks := []resources.Stack{
						{Name: "Stack2", Description: "desc2", State: "DEPRECATED"},
						{Name: "stack1", Description: "desc1", State: "ACTIVE", Default: true},
					}
					fakeActor.GetStacksReturns(stacks, v7action.Warnings{}, nil)
				})

				It("prints the default column as the fourth column", func() {
					Expect(testUI.Out).To(Say(`name\s+description\s+state\s+default`))
					Expect(testUI.Out).To(Say(`stack1\s+desc1\s+ACTIVE\s+true`))
					Expect(testUI.Out).To(Say(`Stack2\s+desc2\s+DEPRECATED\s+false`))
				})

				When("none of the stacks is the default", func() {
					BeforeEach(func() {
						fakeActor.GetStacksReturns([]resources.Stack{{Name: "stack1", Description: "desc1", State: "ACTIVE"}}, v7action.Warnings{}, nil)
					})

					It("still prints the default column", func() {
						Expect(testUI.Out).To(Say(`name\s+description\s+state\s+default`))
						Expect(testUI.Out).To(Say(`stack1\s+desc1\s+ACTIVE\s+false`))
					})
				})
			})

			Context("when the API does not support the default flag", func() {
				BeforeEach(func() {
					fakeConfig.APIVersionReturns("3.131.0")
					stacks := []resources.Stack{
						{Name: "stack1", Description: "desc1", State: "ACTIVE", Default: true},
					}
					fakeActor.GetStacksReturns(stacks, v7action.Warnings{}, nil)
				})

				It("does not print the default column", func() {
					Expect(testUI.Out).To(Say(`name\s+description\s+state`))
					Expect(testUI.Out).ToNot(Say(`default`))
				})
			})

			Context("when stacks have state", func() {
				BeforeEach(func() {
					stacks := []resources.Stack{
						{Name: "Stack2", Description: "desc2", State: "DEPRECATED"},
						{Name: "stack1", Description: "desc1", State: "ACTIVE"},
					}
					fakeActor.GetStacksReturns(stacks, v7action.Warnings{"warning-1", "warning-2"}, nil)
				})

				It("prints warnings", func() {
					Expect(testUI.Err).To(Say(`warning-1`))
					Expect(testUI.Err).To(Say(`warning-2`))
				})

				It("prints the list of stacks in alphabetical order with state column", func() {
					Expect(testUI.Out).To(Say(`name\s+description\s+state`))
					Expect(testUI.Out).To(Say(`stack1\s+desc1\s+ACTIVE`))
					Expect(testUI.Out).To(Say(`Stack2\s+desc2\s+DEPRECATED`))
					Expect(testUI.Out).ToNot(Say(`default`))
				})

				It("prints the flavor text", func() {
					Expect(testUI.Out).To(Say("Getting stacks as banana\\.\\.\\."))
				})
			})
		})
	})
})
