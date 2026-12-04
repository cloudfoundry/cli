package ccv3_test

import (
	"code.cloudfoundry.org/cli/v9/api/cloudcontroller/ccerror"
	. "code.cloudfoundry.org/cli/v9/api/cloudcontroller/ccv3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/ghttp"
	"net/http"
)

var _ = Describe("Service Account Prefix API", func() {
	var client *Client
	BeforeEach(func() { client, _ = NewTestClient() })
	It("allocates the prefix atomically with org creation", func() {
		server.AppendHandlers(CombineHandlers(VerifyRequest(http.MethodPost, "/v3/organizations"), VerifyJSON(`{"name":"acme","suspended":false,"service_account_prefix":"acme-payments"}`), RespondWith(http.StatusCreated, `{"guid":"org-guid","service_account_prefix":"acme-payments"}`)))
		org, _, err := client.CreateOrganizationWithServiceAccountPrefix("acme", "acme-payments")
		Expect(err).NotTo(HaveOccurred())
		Expect(org.ServiceAccountPrefix).To(Equal("acme-payments"))
		Expect(server.ReceivedRequests()).To(HaveLen(1))
	})
	It("patches only the prefix without renaming or unsuspending the organization", func() {
		server.AppendHandlers(CombineHandlers(
			VerifyRequest(http.MethodPatch, "/v3/organizations/org-guid"),
			VerifyJSON(`{"service_account_prefix":"acme-payments"}`),
			RespondWith(http.StatusOK, `{"guid":"org-guid","name":"acme","suspended":true,"service_account_prefix":"acme-payments"}`, http.Header{"X-Cf-Warnings": {"warning"}}),
		))
		org, warnings, err := client.SetOrganizationServiceAccountPrefix("org-guid", "acme-payments")
		Expect(err).NotTo(HaveOccurred())
		Expect(org.ServiceAccountPrefix).To(Equal("acme-payments"))
		Expect(org.Suspended).To(BeTrue())
		Expect(warnings).To(ConsistOf("warning"))
		Expect(server.ReceivedRequests()).To(HaveLen(1))
	})
	It("returns allocation denial without success", func() {
		server.AppendHandlers(RespondWith(http.StatusForbidden, `{"errors":[{"code":10003,"title":"CF-NotAuthorized","detail":"admin only"}]}`))
		_, _, err := client.SetOrganizationServiceAccountPrefix("org-guid", "taken-prefix")
		Expect(err).To(MatchError(ccerror.ForbiddenError{Message: "admin only"}))
	})
})
