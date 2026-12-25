package isolated

import (
	"fmt"

	. "code.cloudfoundry.org/cli/v9/cf/util/testhelpers/matchers"

	"code.cloudfoundry.org/cli/v9/integration/helpers"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gbytes"
	. "github.com/onsi/gomega/gexec"
)

var _ = Describe("delete-stack command", func() {
	var stackName string

	BeforeEach(func() {
		stackName = helpers.NewStackName()
	})

	Describe("help", func() {
		It("appears in cf help -a", func() {
			session := helpers.CF("help", "-a")
			Eventually(session).Should(Exit(0))
			Expect(session).To(HaveCommandInCategoryWithDescription("delete-stack", "APPS", "Delete a stack"))
		})

		It("displays command usage to output", func() {
			session := helpers.CF("delete-stack", "--help")
			Eventually(session).Should(Say("NAME:"))
			Eventually(session).Should(Say("delete-stack - Delete a stack"))
			Eventually(session).Should(Say("USAGE:"))
			Eventually(session).Should(Say(`cf delete-stack STACK_NAME \[-f\]`))
			Eventually(session).Should(Say("OPTIONS:"))
			Eventually(session).Should(Say(`--force, -f\s+Force deletion without confirmation`))
			Eventually(session).Should(Say("SEE ALSO:"))
			Eventually(session).Should(Say("stack, stacks, update-stack"))
			Eventually(session).Should(Exit(0))
		})
	})

	When("the stack name is not provided", func() {
		It("displays an error and help, and exits 1", func() {
			session := helpers.CF("delete-stack")
			Eventually(session.Err).Should(Say("Incorrect Usage: the required argument `STACK_NAME` was not provided"))
			Eventually(session).Should(Say("NAME:"))
			Eventually(session).Should(Exit(1))
		})
	})

	When("the environment is not setup correctly", func() {
		It("fails with the appropriate errors", func() {
			helpers.CheckEnvironmentTargetedCorrectly(false, false, ReadOnlyOrg, "delete-stack", "-f", stackName)
		})
	})

	When("the environment is set up correctly", func() {
		var username string

		BeforeEach(func() {
			helpers.LoginCF()
			username, _ = helpers.GetCredentials()
		})

		When("the stack does not exist", func() {
			It("displays a warning and exits 0", func() {
				session := helpers.CF("delete-stack", "-f", stackName)
				Eventually(session).Should(Say(`Deleting stack %s as %s\.\.\.`, stackName, username))
				Eventually(session.Err).Should(Say("Stack '%s' does not exist.", stackName))
				Eventually(session).Should(Say("OK"))
				Eventually(session).Should(Exit(0))
			})
		})

		When("the stack exists", func() {
			BeforeEach(func() {
				helpers.CreateStack(stackName)
			})

			It("deletes the stack when forced", func() {
				session := helpers.CF("delete-stack", "-f", stackName)
				Eventually(session).Should(Say(`Deleting stack %s as %s\.\.\.`, stackName, username))
				Eventually(session).Should(Say("OK"))
				Eventually(session).Should(Exit(0))

				session = helpers.CF("stack", stackName)
				Eventually(session.Err).Should(Say("Stack '%s' not found", stackName))
				Eventually(session).Should(Exit(1))
			})

			It("deletes the stack when the user confirms", func() {
				buffer := NewBuffer()
				_, err := buffer.Write([]byte("y\n"))
				Expect(err).ToNot(HaveOccurred())

				session := helpers.CFWithStdin(buffer, "delete-stack", stackName)
				Eventually(session).Should(Say(`Really delete the stack %s\?`, stackName))
				Eventually(session).Should(Say("OK"))
				Eventually(session).Should(Exit(0))
			})

			When("the user does not confirm", func() {
				AfterEach(func() {
					helpers.DeleteStack(stackName)
				})

				It("does not delete the stack", func() {
					buffer := NewBuffer()
					_, err := buffer.Write([]byte("n\n"))
					Expect(err).ToNot(HaveOccurred())

					session := helpers.CFWithStdin(buffer, "delete-stack", stackName)
					Eventually(session).Should(Say(`Really delete the stack %s\?`, stackName))
					Eventually(session).Should(Say("Stack '%s' has not been deleted.", stackName))
					Eventually(session).Should(Exit(0))
				})
			})

			When("an app is using the stack", func() {
				var orgName string

				BeforeEach(func() {
					orgName = helpers.NewOrgName()
					spaceName := helpers.NewSpaceName()
					helpers.SetupCF(orgName, spaceName)

					body := fmt.Sprintf(
						`{"name":"%s","lifecycle":{"type":"buildpack","data":{"stack":"%s"}},"relationships":{"space":{"data":{"guid":"%s"}}}}`,
						helpers.NewAppName(), stackName, helpers.GetSpaceGUID(spaceName),
					)
					session := helpers.CF("curl", "--fail", "-X", "POST", "/v3/apps", "-d", body)
					Eventually(session).Should(Exit(0))
				})

				AfterEach(func() {
					Eventually(helpers.CF("delete-org", "-f", orgName)).Should(Exit(0))
					helpers.DeleteStack(stackName)
				})

				It("fails and does not delete the stack", func() {
					session := helpers.CF("delete-stack", "-f", stackName)
					Eventually(session.Err).Should(Say("Cannot delete stack '%s' because apps are currently using the stack.", stackName))
					Eventually(session).Should(Say("FAILED"))
					Eventually(session).Should(Exit(1))
				})
			})
		})
	})
})
