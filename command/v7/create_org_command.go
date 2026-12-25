package v7

import (
	"code.cloudfoundry.org/cli/v9/actor/v7action"
	"code.cloudfoundry.org/cli/v9/api/cloudcontroller/ccerror"
	"code.cloudfoundry.org/cli/v9/command/flag"
	"code.cloudfoundry.org/cli/v9/resources"
)

type CreateOrgCommand struct {
	BaseCommand

	RequiredArgs         flag.Organization `positional-args:"yes"`
	Quota                string            `short:"q" long:"quota" description:"Quota to assign to the newly created org"`
	ServiceAccountPrefix string            `long:"service-account-prefix" description:"Allocate an immutable service account prefix at creation (admin-only)"`
	usage                interface{}       `usage:"CF_NAME create-org ORG [-q ORG_QUOTA] [--service-account-prefix PREFIX]"`
	relatedCommands      interface{}       `related_commands:"create-space, orgs, org-quotas, set-org-role"`
}

func (cmd CreateOrgCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(false, false)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	orgName := cmd.RequiredArgs.Organization

	cmd.UI.DisplayTextWithFlavor("Creating org {{.Organization}} as {{.User}}...",
		map[string]interface{}{
			"User":         user.Name,
			"Organization": orgName,
		})

	var org resources.Organization
	var warnings v7action.Warnings
	if cmd.ServiceAccountPrefix != "" {
		cmd.UI.DisplayText("The service account prefix is immutable and remains reserved after org deletion. Allocation requires platform-admin permission.")
		org, warnings, err = cmd.Actor.CreateOrganizationWithServiceAccountPrefix(orgName, cmd.ServiceAccountPrefix)
	} else {
		org, warnings, err = cmd.Actor.CreateOrganization(orgName)
	}

	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		if _, ok := err.(ccerror.OrganizationNameTakenError); ok && cmd.ServiceAccountPrefix == "" {
			cmd.UI.DisplayText(err.Error())
			cmd.UI.DisplayOK()
			return nil
		}
		return err
	}
	cmd.UI.DisplayOK()

	if cmd.Quota != "" {
		cmd.UI.DisplayTextWithFlavor("Setting org quota {{.Quota}} to org {{.Organization}} as {{.User}}...",
			map[string]interface{}{
				"Quota":        cmd.Quota,
				"Organization": orgName,
				"User":         user.Name,
			})
		warnings, err = cmd.Actor.ApplyOrganizationQuotaByName(cmd.Quota, org.GUID)
		cmd.UI.DisplayWarnings(warnings)
		if err != nil {
			return err
		}
		cmd.UI.DisplayOK()
	}

	cmd.UI.DisplayText(`TIP: Use 'cf target -o "{{.Organization}}"' to target new org`,
		map[string]interface{}{
			"Organization": orgName,
		})

	return nil
}
