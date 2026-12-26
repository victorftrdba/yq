package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var completionCmd = &cobra.Command{
	Use:     "completion [bash|zsh|fish|powershell]",
	Aliases: []string{"shell-completion"},
	Short:   "Generate the autocompletion script for the specified shell",
	Long: `To load completions:

Bash:

$ source <(yq completion bash)

# To load completions for each session, execute once:
Linux:
  $ yq completion bash > /etc/bash_completion.d/yq
MacOS:
  $ yq completion bash > /usr/local/etc/bash_completion.d/yq

Zsh:

# If shell completion is not already enabled in your environment you will need
# to enable it.  You can execute the following once:

$ echo "autoload -U compinit; compinit" >> ~/.zshrc

# To load completions for each session, execute once:
$ yq completion zsh > "${fpath[1]}/_yq"

# You will need to start a new shell for this setup to take effect.

Fish:

$ yq completion fish | source

# To load completions for each session, execute once:
$ yq completion fish > ~/.config/fish/completions/yq.fish
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	RunE: func(cmd *cobra.Command, args []string) error {
		var err error = nil
		switch args[0] {
		case "bash":
			err = cmd.Root().GenBashCompletionV2(os.Stdout, true)
		case "zsh":
			err = cmd.Root().GenZshCompletion(os.Stdout)
		case "fish":
			root := cmd.Root()
			if err := root.GenFishCompletion(os.Stdout, true); err != nil {
				return err
			}
			err = writeFishFileCompletion(root)
		case "powershell":
			err = cmd.Root().GenPowerShellCompletion(os.Stdout)
		}
		return err

	},
}

func writeFishFileCompletion(root *cobra.Command) error {
	root.InitDefaultHelpFlag()
	var specs []string
	root.NonInheritedFlags().VisitAll(func(flag *pflag.Flag) {
		spec := flag.Name + "="
		if flag.NoOptDefVal != "" {
			spec += "?"
		}
		if flag.Shorthand != "" {
			spec = flag.Shorthand + "/" + spec
		}
		specs = append(specs, fmt.Sprintf("%q", spec))
	})

	_, err := fmt.Fprintf(os.Stdout, `
function __yq_complete_root_files
    set -l token (commandline -ct)
    string match -q -- '-*' "$token"; and return 1

    set -l words (commandline -opc)
    argparse --stop-nonopt %s -- $words[2..-1] 2>/dev/null; or return 1
    not set -q argv[1]; and not set -q _flag_help; and not set -q _flag_version
end

complete -c yq -F -n '__yq_complete_root_files'
`, strings.Join(specs, " "))
	return err
}
