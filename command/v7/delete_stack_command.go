package v7

import (
	"code.cloudfoundry.org/cli/v8/actor/actionerror"
	"code.cloudfoundry.org/cli/v8/command/flag"
)

type DeleteStackCommand struct {
	BaseCommand

	RequiredArgs    flag.StackName `positional-args:"yes"`
	Force           bool           `long:"force" short:"f" description:"Force deletion without confirmation"`
	usage           interface{}    `usage:"CF_NAME delete-stack STACK_NAME [-f]"`
	relatedCommands interface{}    `related_commands:"stack, stacks, update-stack"`
}

func (cmd DeleteStackCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(false, false)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	if !cmd.Force {
		deleteStack, promptErr := cmd.UI.DisplayBoolPrompt(false, "Really delete the stack {{.StackName}}?", map[string]interface{}{
			"StackName": cmd.RequiredArgs.StackName,
		})
		if promptErr != nil {
			return promptErr
		}

		if !deleteStack {
			cmd.UI.DisplayText("Stack '{{.StackName}}' has not been deleted.", map[string]interface{}{
				"StackName": cmd.RequiredArgs.StackName,
			})
			return nil
		}
	}

	cmd.UI.DisplayTextWithFlavor("Deleting stack {{.StackName}} as {{.Username}}...", map[string]interface{}{
		"StackName": cmd.RequiredArgs.StackName,
		"Username":  user.Name,
	})

	warnings, err := cmd.Actor.DeleteStackByName(cmd.RequiredArgs.StackName)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		if _, ok := err.(actionerror.StackNotFoundError); !ok {
			return err
		}
		cmd.UI.DisplayWarning("Stack '{{.StackName}}' does not exist.", map[string]interface{}{
			"StackName": cmd.RequiredArgs.StackName,
		})
	}

	cmd.UI.DisplayOK()

	return nil
}
