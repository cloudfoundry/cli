package v7_test

import (
	"errors"

	"code.cloudfoundry.org/cli/v9/actor/actionerror"
	"code.cloudfoundry.org/cli/v9/actor/v7action"
	"code.cloudfoundry.org/cli/v9/command/commandfakes"
	. "code.cloudfoundry.org/cli/v9/command/v7"
	"code.cloudfoundry.org/cli/v9/command/v7/v7fakes"
	"code.cloudfoundry.org/cli/v9/util/configv3"
	"code.cloudfoundry.org/cli/v9/util/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
)

var _ = Describe("delete-stack Command", func() {
	var (
		cmd             DeleteStackCommand
		testUI          *ui.UI
		fakeConfig      *commandfakes.FakeConfig
		fakeSharedActor *commandfakes.FakeSharedActor
		fakeActor       *v7fakes.FakeActor
		input           *Buffer
		executeErr      error
	)

	BeforeEach(func() {
		input = NewBuffer()
		testUI = ui.NewTestUI(input, NewBuffer(), NewBuffer())
		fakeConfig = new(commandfakes.FakeConfig)
		fakeSharedActor = new(commandfakes.FakeSharedActor)
		fakeActor = new(v7fakes.FakeActor)
		fakeActor.GetCurrentUserReturns(configv3.User{Name: "some-user"}, nil)

		cmd = DeleteStackCommand{
			BaseCommand: BaseCommand{
				UI:          testUI,
				Config:      fakeConfig,
				SharedActor: fakeSharedActor,
				Actor:       fakeActor,
			},
		}
		cmd.RequiredArgs.StackName = "some-stack"
	})

	JustBeforeEach(func() {
		executeErr = cmd.Execute(nil)
	})

	When("checking the target fails", func() {
		BeforeEach(func() {
			fakeSharedActor.CheckTargetReturns(actionerror.NotLoggedInError{BinaryName: "faceman"})
		})

		It("returns the error", func() {
			Expect(executeErr).To(MatchError(actionerror.NotLoggedInError{BinaryName: "faceman"}))

			Expect(fakeSharedActor.CheckTargetCallCount()).To(Equal(1))
			checkTargetedOrg, checkTargetedSpace := fakeSharedActor.CheckTargetArgsForCall(0)
			Expect(checkTargetedOrg).To(BeFalse())
			Expect(checkTargetedSpace).To(BeFalse())
			Expect(fakeActor.DeleteStackByNameCallCount()).To(Equal(0))
		})
	})

	When("getting the current user fails", func() {
		BeforeEach(func() {
			fakeActor.GetCurrentUserReturns(configv3.User{}, errors.New("current-user-error"))
		})

		It("returns the error", func() {
			Expect(executeErr).To(MatchError("current-user-error"))
			Expect(fakeActor.DeleteStackByNameCallCount()).To(Equal(0))
		})
	})

	When("the force flag is not provided", func() {
		When("the user inputs yes", func() {
			BeforeEach(func() {
				_, err := input.Write([]byte("y\n"))
				Expect(err).ToNot(HaveOccurred())
			})

			It("prompts and deletes the stack", func() {
				Expect(executeErr).ToNot(HaveOccurred())
				Expect(testUI.Out).To(Say(`Really delete the stack some-stack\? \[yN\]`))
				Expect(testUI.Out).To(Say(`Deleting stack some-stack as some-user\.\.\.`))
				Expect(testUI.Out).To(Say("OK"))
				Expect(fakeActor.DeleteStackByNameCallCount()).To(Equal(1))
			})
		})

		When("the user inputs no", func() {
			BeforeEach(func() {
				_, err := input.Write([]byte("n\n"))
				Expect(err).ToNot(HaveOccurred())
			})

			It("does not delete the stack", func() {
				Expect(executeErr).ToNot(HaveOccurred())
				Expect(testUI.Out).To(Say("Stack 'some-stack' has not been deleted."))
				Expect(fakeActor.DeleteStackByNameCallCount()).To(Equal(0))
			})
		})

		When("the user chooses the default", func() {
			BeforeEach(func() {
				_, err := input.Write([]byte("\n"))
				Expect(err).ToNot(HaveOccurred())
			})

			It("does not delete the stack", func() {
				Expect(executeErr).ToNot(HaveOccurred())
				Expect(testUI.Out).To(Say("Stack 'some-stack' has not been deleted."))
				Expect(fakeActor.DeleteStackByNameCallCount()).To(Equal(0))
			})
		})

		When("the prompt fails", func() {
			BeforeEach(func() {
				_, err := input.Write([]byte("e\n"))
				Expect(err).ToNot(HaveOccurred())
			})

			It("returns the error and does not delete the stack", func() {
				Expect(executeErr).To(HaveOccurred())
				Expect(fakeActor.DeleteStackByNameCallCount()).To(Equal(0))
			})
		})
	})

	When("the force flag is provided", func() {
		BeforeEach(func() {
			cmd.Force = true
		})

		When("deleting the stack succeeds", func() {
			BeforeEach(func() {
				fakeActor.DeleteStackByNameReturns(v7action.Warnings{"some-warning"}, nil)
			})

			It("deletes the stack without prompting and displays warnings", func() {
				Expect(executeErr).ToNot(HaveOccurred())
				Expect(testUI.Out).ToNot(Say("Really delete"))
				Expect(testUI.Out).To(Say(`Deleting stack some-stack as some-user\.\.\.`))
				Expect(testUI.Out).To(Say("OK"))
				Expect(testUI.Err).To(Say("some-warning"))

				Expect(fakeActor.DeleteStackByNameCallCount()).To(Equal(1))
				Expect(fakeActor.DeleteStackByNameArgsForCall(0)).To(Equal("some-stack"))
			})
		})

		When("the stack does not exist", func() {
			BeforeEach(func() {
				fakeActor.DeleteStackByNameReturns(v7action.Warnings{"some-warning"}, actionerror.StackNotFoundError{Name: "some-stack"})
			})

			It("displays a warning and succeeds", func() {
				Expect(executeErr).ToNot(HaveOccurred())
				Expect(testUI.Err).To(Say("some-warning"))
				Expect(testUI.Err).To(Say("Stack 'some-stack' does not exist."))
				Expect(testUI.Out).To(Say("OK"))
			})
		})

		When("deleting the stack fails", func() {
			BeforeEach(func() {
				fakeActor.DeleteStackByNameReturns(v7action.Warnings{"some-warning"}, errors.New("delete-error"))
			})

			It("displays warnings and returns the error", func() {
				Expect(executeErr).To(MatchError("delete-error"))
				Expect(testUI.Err).To(Say("some-warning"))
				Expect(testUI.Out).ToNot(Say("OK"))
			})
		})
	})
})
