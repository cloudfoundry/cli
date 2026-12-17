package ccv3_test

import (
	"fmt"
	"net/http"

	"code.cloudfoundry.org/cli/v8/api/cloudcontroller/ccerror"
	. "code.cloudfoundry.org/cli/v8/api/cloudcontroller/ccv3"
	"code.cloudfoundry.org/cli/v8/resources"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/ghttp"
)

var _ = Describe("Stacks", func() {
	var client *Client

	BeforeEach(func() {
		client, _ = NewTestClient()
	})

	Describe("GetStacks", func() {
		var (
			query Query

			stacks     []resources.Stack
			warnings   Warnings
			executeErr error
		)

		JustBeforeEach(func() {
			stacks, warnings, executeErr = client.GetStacks(query)
		})

		When("stacks exist", func() {
			BeforeEach(func() {
				response1 := fmt.Sprintf(`{
	"pagination": {
		"next": {
			"href": "%s/v3/stacks?names=some-stack-name&page=2&per_page=2"
		}
	},
  "resources": [
    {
	"name": "stack-name-1",
	"guid": "stack-guid-1",
	"description": "stack desc 1",
	"state": "ACTIVE"
    },
    {
      	"name": "stack-name-2",
      	"guid": "stack-guid-2",
		"description": "stack desc 2"
    }
  ]
}`, server.URL())
				response2 := `{
	"pagination": {
		"next": null
	},
	"resources": [
	  {
		"name": "stack-name-3",
		  "guid": "stack-guid-3",
		"description": "stack desc 3",
		"state": "DEPRECATED"
		}
	]
}`

				server.AppendHandlers(
					CombineHandlers(
						VerifyRequest(http.MethodGet, "/v3/stacks", "names=some-stack-name"),
						RespondWith(http.StatusOK, response1, http.Header{"X-Cf-Warnings": {"this is a warning"}}),
					),
				)
				server.AppendHandlers(
					CombineHandlers(
						VerifyRequest(http.MethodGet, "/v3/stacks", "names=some-stack-name&page=2&per_page=2"),
						RespondWith(http.StatusOK, response2, http.Header{"X-Cf-Warnings": {"this is another warning"}}),
					),
				)

				query = Query{
					Key:    NameFilter,
					Values: []string{"some-stack-name"},
				}
			})

			It("returns the queried stacks and all warnings", func() {
				Expect(executeErr).NotTo(HaveOccurred())

				Expect(stacks).To(ConsistOf(
					resources.Stack{Name: "stack-name-1", GUID: "stack-guid-1", Description: "stack desc 1", State: "ACTIVE"},
					resources.Stack{Name: "stack-name-2", GUID: "stack-guid-2", Description: "stack desc 2", State: ""},
					resources.Stack{Name: "stack-name-3", GUID: "stack-guid-3", Description: "stack desc 3", State: "DEPRECATED"},
				))
				Expect(warnings).To(ConsistOf("this is a warning", "this is another warning"))
			})
		})

		When("the cloud controller returns errors and warnings", func() {
			BeforeEach(func() {
				response := `{
  "errors": [
    {
      "code": 10008,
      "detail": "The request is semantically invalid: command presence",
      "title": "CF-UnprocessableEntity"
    },
    {
      "code": 10010,
      "detail": "stack not found",
      "title": "CF-stackNotFound"
    }
  ]
}`
				server.AppendHandlers(
					CombineHandlers(
						VerifyRequest(http.MethodGet, "/v3/stacks"),
						RespondWith(http.StatusTeapot, response, http.Header{"X-Cf-Warnings": {"this is a warning"}}),
					),
				)
			})

			It("returns the error and all warnings", func() {
				Expect(executeErr).To(MatchError(ccerror.MultiError{
					ResponseCode: http.StatusTeapot,
					Errors: []ccerror.V3Error{
						{
							Code:   10008,
							Detail: "The request is semantically invalid: command presence",
							Title:  "CF-UnprocessableEntity",
						},
						{
							Code:   10010,
							Detail: "stack not found",
							Title:  "CF-stackNotFound",
						},
					},
				}))
				Expect(warnings).To(ConsistOf("this is a warning"))
			})
		})
	})

	Describe("UpdateStack", func() {
		var (
			stackGUID string
			state     string
			reason    string
			stack     resources.Stack
			warnings  Warnings
			err       error
		)

		BeforeEach(func() {
			stackGUID = "some-stack-guid"
			state = "DEPRECATED"
			reason = ""
		})

		JustBeforeEach(func() {
			stack, warnings, err = client.UpdateStack(stackGUID, state, reason)
		})

		When("the request succeeds", func() {
			BeforeEach(func() {
				server.AppendHandlers(
					CombineHandlers(
						VerifyRequest(http.MethodPatch, "/v3/stacks/some-stack-guid"),
						VerifyJSONRepresenting(map[string]string{
							"state": "DEPRECATED",
						}),
						RespondWith(http.StatusOK, `{
						"guid": "some-stack-guid",
						"name": "some-stack",
						"description": "some description",
						"state": "DEPRECATED"
					}`, http.Header{"X-Cf-Warnings": {"this is a warning"}}),
					),
				)
			})

			It("returns the updated stack and warnings", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(warnings).To(ConsistOf("this is a warning"))
				Expect(stack).To(Equal(resources.Stack{
					GUID:        "some-stack-guid",
					Name:        "some-stack",
					Description: "some description",
					State:       "DEPRECATED",
				}))
			})
		})

		When("a reason is provided", func() {
			BeforeEach(func() {
				reason = "Use cflinuxfs4 instead"
				server.AppendHandlers(
					CombineHandlers(
						VerifyRequest(http.MethodPatch, "/v3/stacks/some-stack-guid"),
						VerifyJSONRepresenting(map[string]string{
							"state":        "DEPRECATED",
							"state_reason": "Use cflinuxfs4 instead",
						}),
						RespondWith(http.StatusOK, `{
						"guid": "some-stack-guid",
						"name": "some-stack",
						"description": "some description",
						"state": "DEPRECATED",
						"state_reason": "Use cflinuxfs4 instead"
					}`, http.Header{"X-Cf-Warnings": {"this is a warning"}}),
					),
				)
			})

			It("returns the updated stack with reason and warnings", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(warnings).To(ConsistOf("this is a warning"))
				Expect(stack).To(Equal(resources.Stack{
					GUID:        "some-stack-guid",
					Name:        "some-stack",
					Description: "some description",
					State:       "DEPRECATED",
					StateReason: "Use cflinuxfs4 instead",
				}))
			})
		})

		When("the cloud controller returns an error", func() {
			BeforeEach(func() {
				server.AppendHandlers(
					CombineHandlers(
						VerifyRequest(http.MethodPatch, "/v3/stacks/some-stack-guid"),
						RespondWith(http.StatusNotFound, `{"errors":[{"detail":"Stack not found"}]}`, http.Header{"X-Cf-Warnings": {"this is a warning"}}),
					),
				)
			})

			It("returns the error and warnings", func() {
				Expect(err).To(HaveOccurred())
				Expect(warnings).To(ConsistOf("this is a warning"))
			})
		})
	})

	Describe("DeleteStack", func() {
		var (
			warnings Warnings
			err      error
		)

		JustBeforeEach(func() {
			warnings, err = client.DeleteStack("some-stack-guid")
		})

		When("the request succeeds", func() {
			BeforeEach(func() {
				server.AppendHandlers(
					CombineHandlers(
						VerifyRequest(http.MethodDelete, "/v3/stacks/some-stack-guid"),
						RespondWith(http.StatusNoContent, nil, http.Header{"X-Cf-Warnings": {"this is a warning"}}),
					),
				)
			})

			It("returns all warnings", func() {
				Expect(err).ToNot(HaveOccurred())
				Expect(warnings).To(ConsistOf("this is a warning"))
			})
		})

		When("apps are using the stack", func() {
			BeforeEach(func() {
				server.AppendHandlers(
					CombineHandlers(
						VerifyRequest(http.MethodDelete, "/v3/stacks/some-stack-guid"),
						RespondWith(http.StatusUnprocessableEntity, `{
							"errors": [{
								"code": 10008,
								"title": "CF-UnprocessableEntity",
								"detail": "Cannot delete stack 'some-stack' because apps are currently using the stack."
							}]
						}`, http.Header{"X-Cf-Warnings": {"this is a warning"}}),
					),
				)
			})

			It("returns the error and all warnings", func() {
				Expect(err).To(MatchError(ccerror.UnprocessableEntityError{
					Message: "Cannot delete stack 'some-stack' because apps are currently using the stack.",
				}))
				Expect(warnings).To(ConsistOf("this is a warning"))
			})
		})
	})
})
