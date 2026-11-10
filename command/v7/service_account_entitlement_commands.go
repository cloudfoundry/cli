package v7

type serviceAccountSpaceArgs struct {
	Name string `positional-arg-name:"SERVICE_ACCOUNT_NAME" required:"yes"`
	Space string `positional-arg-name:"SPACE" required:"yes"`
}

type EntitleServiceAccountCommand struct {
	BaseCommand
	RequiredArgs serviceAccountSpaceArgs `positional-args:"yes"`
	usage interface{} `usage:"CF_NAME entitle-service-account SERVICE_ACCOUNT_NAME SPACE"`
	relatedCommands interface{} `related_commands:"service-account, unentitle-service-account, bind-service-account"`
}

type UnentitleServiceAccountCommand struct {
	BaseCommand
	RequiredArgs serviceAccountSpaceArgs `positional-args:"yes"`
	usage interface{} `usage:"CF_NAME unentitle-service-account SERVICE_ACCOUNT_NAME SPACE"`
	relatedCommands interface{} `related_commands:"service-account, entitle-service-account, unbind-service-account"`
}

func (cmd EntitleServiceAccountCommand) Execute(args []string) error { return nil }
func (cmd UnentitleServiceAccountCommand) Execute(args []string) error { return nil }
