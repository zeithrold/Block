package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"charm.land/huh/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/zeithrold/block/internal/engine"
)

func newAuthCommand() *cobra.Command {
	auth := &cobra.Command{Use: "auth", Short: "Manage Minecraft accounts"}
	add := &cobra.Command{Use: "add", Short: "Add an account"}
	add.AddCommand(newMicrosoftCommand(), newAuthlibCommand(), &cobra.Command{
		Use: "offline <name>", Short: "Add a local offline player", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			launcher := engine.New("")
			defer launcher.Close()
			account, err := launcher.AddOfflineAccount(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return printSuccess(cmd.ErrOrStderr(), fmt.Sprintf("Added offline account %s.", account.Name))
		},
	})
	auth.AddCommand(add, newAuthQuery("list"), newAuthQuery("status"), newAuthUse(), newAuthRemove())
	return auth
}

func newAuthQuery(name string) *cobra.Command {
	var asJSON bool
	short := "List saved accounts"
	if name == "status" {
		short = "Show the selected account and local credential state"
	}
	cmd := &cobra.Command{
		Use: name, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			launcher := engine.New("")
			defer launcher.Close()
			out := cmd.OutOrStdout()
			if name == "status" {
				status, err := launcher.DefaultAccountStatus()
				if err != nil {
					return err
				}
				if asJSON {
					return json.NewEncoder(out).Encode(status)
				}
				if status.Account == nil {
					_, err := fmt.Fprintln(out, "No default account.")
					return err
				}
				if _, ok := terminalFile(out); ok {
					return printTable(out, []string{"ACCOUNT", "SOURCE", "CREDENTIALS"}, [][]string{
						{accountLabel(*status.Account), providerLabel(status.Account.Provider), credentialLabel(status.State)},
					})
				}
				_, err = fmt.Fprintf(out, "%s (%s): %s\n", accountLabel(*status.Account), status.Account.ID, status.State)
				return err
			}
			state, err := launcher.ListAccounts()
			if err != nil {
				return err
			}
			if asJSON {
				return json.NewEncoder(out).Encode(state)
			}
			if len(state.Accounts) == 0 {
				_, err := fmt.Fprintln(out, "No saved accounts.")
				return err
			}
			if _, ok := terminalFile(out); ok {
				return printAccountTable(out, state)
			}
			for _, account := range state.Accounts {
				marker := " "
				if account.ID == state.DefaultID {
					marker = "*"
				}
				if _, err := fmt.Fprintf(out, "%s %s\t%s\t%s\n", marker, accountLabel(account), account.Provider, account.ID); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Write JSON to standard output")
	return cmd
}

func printAccountTable(out io.Writer, state engine.AccountList) error {
	rows := make([][]string, 0, len(state.Accounts))
	for _, account := range state.Accounts {
		provider := account.Server
		if provider == "" {
			provider = "—"
		}
		marker := ""
		if account.ID == state.DefaultID {
			marker = "Yes"
		}
		rows = append(rows, []string{account.Name, providerLabel(account.Provider), provider, marker})
	}
	return printTable(out, []string{"PLAYER", "SOURCE", "PROVIDER", "DEFAULT"}, rows)
}

func newAuthUse() *cobra.Command {
	return &cobra.Command{
		Use: "use [account]", Short: "Set the default account", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			launcher := engine.New("")
			defer launcher.Close()
			var selector string
			if len(args) == 1 {
				selector = args[0]
			} else {
				if !interactive(cmd) {
					return errors.New("specify an account ID or name when running without a terminal")
				}
				state, err := launcher.ListAccounts()
				if err != nil {
					return err
				}
				if len(state.Accounts) == 0 {
					return errors.New("no saved accounts")
				}
				options := make([]huh.Option[string], 0, len(state.Accounts))
				for _, account := range state.Accounts {
					label := fmt.Sprintf("%s (%s) · %s", accountLabel(account), account.Provider, account.ID)
					options = append(options, huh.NewOption(label, account.ID).Selected(account.ID == state.DefaultID))
				}
				field := huh.NewSelect[string]().Title("Default Minecraft account").Options(options...).Value(&selector)
				if err := huh.NewForm(huh.NewGroup(field)).WithInput(cmd.InOrStdin()).WithOutput(cmd.ErrOrStderr()).RunWithContext(cmd.Context()); err != nil {
					return err
				}
			}
			account, err := launcher.UseAccount(cmd.Context(), selector)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), account.ID)
			return err
		},
	}
}

func newAuthRemove() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "remove <account>", Short: "Remove a saved account", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			launcher := engine.New("")
			defer launcher.Close()
			selector := args[0]
			if !yes && interactive(cmd) {
				account, err := launcher.FindAccount(selector)
				if err != nil {
					return err
				}
				var confirm bool
				field := huh.NewConfirm().Title(fmt.Sprintf("Remove %s (%s)?", accountLabel(account), account.Provider)).Value(&confirm)
				if err := huh.NewForm(huh.NewGroup(field)).WithInput(cmd.InOrStdin()).WithOutput(cmd.ErrOrStderr()).RunWithContext(cmd.Context()); err != nil {
					return err
				}
				if !confirm {
					return nil
				}
				selector = account.ID
			}
			account, err := launcher.RemoveAccount(cmd.Context(), selector)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), account.ID)
			return err
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip interactive confirmation")
	return cmd
}

func interactive(cmd *cobra.Command) bool {
	in, inOK := cmd.InOrStdin().(*os.File)
	out, outOK := cmd.ErrOrStderr().(*os.File)
	return inOK && outOK && term.IsTerminal(in.Fd()) && term.IsTerminal(out.Fd())
}

func accountLabel(account engine.Account) string {
	if account.Server != "" {
		return fmt.Sprintf("%s @ %s", account.Name, account.Server)
	}
	return account.Name
}

func providerLabel(provider string) string {
	switch provider {
	case "microsoft":
		return "Microsoft"
	case "authlib":
		return "Authlib"
	case "offline":
		return "Offline"
	default:
		return provider
	}
}

func credentialLabel(state string) string {
	switch state {
	case "credentials_saved":
		return "Saved locally"
	case "credentials_missing":
		return "Missing"
	case "credential_store_unavailable":
		return "Credential store unavailable"
	case "client_id_missing":
		return "Client ID missing"
	case "reauthentication_required":
		return "Sign-in required"
	case "offline":
		return "Offline account"
	default:
		return state
	}
}
