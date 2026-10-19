package main

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/msjurset/runbook/internal/runbook"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available runbooks",
	Args:  cobra.NoArgs,
	RunE:  runList,
}

func init() {
	listCmd.Flags().Bool("templates", false, "List templates instead of runbooks")
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	showTemplates, _ := cmd.Flags().GetBool("templates")

	var books []*runbook.Runbook
	var err error

	if showTemplates {
		books, err = runbook.DiscoverTemplates(cfg.RunbookDir)
	} else {
		books, err = runbook.Discover(cfg.RunbookDir)
	}
	if err != nil {
		return err
	}

	// Also discover from current directory
	if !showTemplates {
		cwd, _ := os.Getwd()
		if cwd != cfg.RunbookDir {
			local, err := runbook.Discover(cwd)
			if err == nil {
				books = append(books, local...)
			}
		}
	}

	label := "runbooks"
	if showTemplates {
		label = "templates"
	}

	if len(books) == 0 {
		fmt.Printf("No %s found in %s", label, cfg.RunbookDir)
		if !showTemplates {
			fmt.Print(" or current directory")
		}
		fmt.Println(".")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tSTEPS\tDESCRIPTION\tPATH")
	for _, b := range books {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\n", b.Name, len(b.Steps), b.DisplaySummary(), b.FilePath)
	}
	return w.Flush()
}
