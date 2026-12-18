package v7

type SetOrgServiceAccountPrefixCommand struct {
	BaseCommand
	RequiredArgs struct {
		Organization string `positional-arg-name:"ORG" required:"yes"`
		Prefix       string `positional-arg-name:"PREFIX" required:"yes"`
	} `positional-args:"yes"`
	usage           interface{} `usage:"CF_NAME set-org-service-account-prefix ORG PREFIX"`
	relatedCommands interface{} `related_commands:"create-org, org, create-service-account"`
}

func (cmd SetOrgServiceAccountPrefixCommand) Execute(args []string) error {
	if err := cmd.SharedActor.CheckTarget(false, false); err != nil {
		return err
	}
	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}
	cmd.UI.DisplayTextWithFlavor("Allocating service account prefix {{.Prefix}} for org {{.Org}} as {{.User}}...", map[string]interface{}{"Prefix": cmd.RequiredArgs.Prefix, "Org": cmd.RequiredArgs.Organization, "User": user.Name})
	cmd.UI.DisplayText("Once allocated, this prefix cannot be renamed, cleared or reassigned. Org deletion does not release it. Allocation requires platform-admin permission.")
	warnings, err := cmd.Actor.SetOrganizationServiceAccountPrefixByName(cmd.RequiredArgs.Organization, cmd.RequiredArgs.Prefix)
	return cmd.serviceAccountResult(warnings, err, "")
}
