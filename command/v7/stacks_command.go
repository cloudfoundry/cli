package v7

import (
	"sort"
	"strconv"

	"code.cloudfoundry.org/cli/v8/api/cloudcontroller/ccversion"
	"code.cloudfoundry.org/cli/v8/command"
	"code.cloudfoundry.org/cli/v8/resources"
	"code.cloudfoundry.org/cli/v8/util/sorting"
	"code.cloudfoundry.org/cli/v8/util/ui"
)

type StacksCommand struct {
	BaseCommand

	usage           interface{} `usage:"CF_NAME stacks [--labels SELECTOR]\n\nEXAMPLES:\n   CF_NAME stacks\n   CF_NAME stacks --labels 'environment in (production,staging),tier in (backend)'\n   CF_NAME stacks --labels 'env=dev,!chargeback-code,tier in (backend,worker)'"`
	relatedCommands interface{} `related_commands:"create-buildpack, delete-buildpack, stack, update-buildpack, update-stack"`
	Labels          string      `long:"labels" description:"Selector to filter stacks by labels"`
}

func (cmd StacksCommand) Execute(args []string) error {
	err := cmd.SharedActor.CheckTarget(false, false)
	if err != nil {
		return err
	}

	user, err := cmd.Actor.GetCurrentUser()
	if err != nil {
		return err
	}

	cmd.UI.DisplayTextWithFlavor("Getting stacks as {{.Username}}...", map[string]interface{}{
		"Username": user.Name,
	})
	cmd.UI.DisplayNewline()

	stacks, warnings, err := cmd.Actor.GetStacks(cmd.Labels)
	cmd.UI.DisplayWarnings(warnings)
	if err != nil {
		return err
	}

	sort.Slice(stacks, func(i, j int) bool { return sorting.LessIgnoreCase(stacks[i].Name, stacks[j].Name) })

	cmd.displayTable(stacks)

	return nil
}

func (cmd StacksCommand) displayTable(stacks []resources.Stack) {
	if len(stacks) > 0 {
		// The state column is only shown if the API returned a state
		hasState := false
		for _, stack := range stacks {
			if stack.State != "" {
				hasState = true
				break
			}
		}

		// The default column is only shown if the API supports it
		hasDefault := command.MinimumCCAPIVersionCheck(cmd.Config.APIVersion(), ccversion.MinVersionStackDefault) == nil

		header := []string{"name", "description"}
		if hasState {
			header = append(header, "state")
		}
		if hasDefault {
			header = append(header, "default")
		}
		keyValueTable := [][]string{header}

		for _, stack := range stacks {
			row := []string{stack.Name, stack.Description}
			if hasState {
				row = append(row, stack.State)
			}
			if hasDefault {
				row = append(row, strconv.FormatBool(stack.Default))
			}
			keyValueTable = append(keyValueTable, row)
		}

		cmd.UI.DisplayTableWithHeader("", keyValueTable, ui.DefaultTableSpacePadding)
	} else {
		cmd.UI.DisplayText("No stacks found.")
	}
}
