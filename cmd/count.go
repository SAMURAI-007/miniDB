package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var countCmd = &cobra.Command{
	Use:   "count",
	Short: "Print total number of records",
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := getStore()
		if err != nil {
			return err
		}

		count, err := db.Count()
		if err != nil {
			return err
		}

		cmd.Print(formatTable([]string{"COUNT"}, [][]string{{fmt.Sprintf("%d", count)}}))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(countCmd)
}
