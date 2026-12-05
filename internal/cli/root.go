package cli

import "github.com/spf13/cobra"

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "block-cli",
		Short:         "Minecraft launcher CLI",
		SilenceErrors: true,
		SilenceUsage:  true,
	}
	root.AddCommand(newAuthCommand(), newCurseForgeCommand(), newJavaCommand(), newVersionsCommand(), newLaunchCommand(), newGameCommand(), newDoctorCommand())
	return root
}
