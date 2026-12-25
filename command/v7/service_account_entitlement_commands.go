package v7

type serviceAccountSpaceArgs struct {
	Name  string `positional-arg-name:"SERVICE_ACCOUNT_NAME" required:"yes"`
	Space string `positional-arg-name:"SPACE" required:"yes"`
}

type EntitleServiceAccountCommand struct {
	BaseCommand
	RequiredArgs    serviceAccountSpaceArgs `positional-args:"yes"`
	usage           interface{}             `usage:"CF_NAME entitle-service-account SERVICE_ACCOUNT_NAME SPACE"`
	relatedCommands interface{}             `related_commands:"service-account, unentitle-service-account, bind-service-account"`
}

type UnentitleServiceAccountCommand struct {
	BaseCommand
	RequiredArgs    serviceAccountSpaceArgs `positional-args:"yes"`
	usage           interface{}             `usage:"CF_NAME unentitle-service-account SERVICE_ACCOUNT_NAME SPACE"`
	relatedCommands interface{}             `related_commands:"service-account, entitle-service-account, unbind-service-account"`
}

func (cmd EntitleServiceAccountCommand) Execute(args []string) error {
	if err := cmd.serviceAccountOrgIntro("Entitling service account", cmd.RequiredArgs.Name); err != nil {
		return err
	}
	warnings, err := cmd.Actor.SetServiceAccountSpaceEntitlement(cmd.RequiredArgs.Name, cmd.RequiredArgs.Space, cmd.Config.TargetedOrganization().GUID, true)
	return cmd.serviceAccountResult(warnings, err, "Access granted to this account applies to every app using the account, in every entitled space. Entitlement does not grant Cloud Controller roles or external permissions.")
}
func (cmd UnentitleServiceAccountCommand) Execute(args []string) error {
	if err := cmd.serviceAccountOrgIntro("Unentitling service account", cmd.RequiredArgs.Name); err != nil {
		return err
	}
	warnings, err := cmd.Actor.SetServiceAccountSpaceEntitlement(cmd.RequiredArgs.Name, cmd.RequiredArgs.Space, cmd.Config.TargetedOrganization().GUID, false)
	return cmd.serviceAccountResult(warnings, err, "Existing tokens and certificates are not revoked.")
}
