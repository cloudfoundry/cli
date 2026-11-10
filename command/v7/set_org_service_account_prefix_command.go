package v7

type SetOrgServiceAccountPrefixCommand struct {
	BaseCommand
	RequiredArgs struct {
		Organization string `positional-arg-name:"ORG" required:"yes"`
		Prefix string `positional-arg-name:"PREFIX" required:"yes"`
	} `positional-args:"yes"`
	usage interface{} `usage:"CF_NAME set-org-service-account-prefix ORG PREFIX"`
	relatedCommands interface{} `related_commands:"create-org, org, create-service-account"`
}

func (cmd SetOrgServiceAccountPrefixCommand) Execute(args []string) error { return nil }
