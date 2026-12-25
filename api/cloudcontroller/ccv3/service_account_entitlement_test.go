package ccv3_test

import (
	"code.cloudfoundry.org/cli/v9/api/cloudcontroller/ccerror"
	. "code.cloudfoundry.org/cli/v9/api/cloudcontroller/ccv3"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/ghttp"
	"net/http"
)

var _ = Describe("Service Account Entitlement API", func() {
	var client *Client
	BeforeEach(func() { client, _ = NewTestClient() })
	DescribeTable("changes only the requested entitlement and preserves warnings", func(entitled bool, method, path string) {
		handlers := []http.HandlerFunc{VerifyRequest(method, path)}
		if entitled {
			handlers = append(handlers, VerifyJSON(`{"data":[{"guid":"space-guid"}]}`))
		}
		handlers = append(handlers, RespondWith(http.StatusOK, `{"data":[]}`, http.Header{"X-Cf-Warnings": {"entitlement warning"}}))
		server.AppendHandlers(CombineHandlers(handlers...))
		warnings, err := client.UpdateServiceAccountSpaceEntitlement("account-guid", "space-guid", entitled)
		Expect(err).NotTo(HaveOccurred())
		Expect(server.ReceivedRequests()).To(HaveLen(1))
		Expect(warnings).To(ConsistOf("entitlement warning"))
	}, Entry("entitle", true, http.MethodPost, "/v3/service_accounts/account-guid/relationships/spaces"), Entry("unentitle", false, http.MethodDelete, "/v3/service_accounts/account-guid/relationships/spaces/space-guid"))
	It("returns in-use revocation failure and warnings", func() {
		server.AppendHandlers(RespondWith(http.StatusUnprocessableEntity, `{"errors":[{"code":10008,"title":"CF-UnprocessableEntity","detail":"still assigned or in use"}]}`, http.Header{"X-Cf-Warnings": {"warning"}}))
		warnings, err := client.UpdateServiceAccountSpaceEntitlement("account-guid", "space-guid", false)
		Expect(err).To(MatchError(ccerror.UnprocessableEntityError{Message: "still assigned or in use"}))
		Expect(warnings).To(ConsistOf("warning"))
	})
})
