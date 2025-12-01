package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"minidb/internal/storage"
)

var deleteCmd = &cobra.Command{
	Use:   "delete <KEY>",
	Short: "Delete a record by key",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := getStore()
		if err != nil {
			return err
		}
		rec, err := db.Delete(args[0])
		if err != nil {
			if err == storage.ErrNotFound {
				return fmt.Errorf("KEY %s not found", args[0])
			}
			return err
		}

		cmd.Print(formatTable(
			[]string{"KEY", "VALUE"},
			[][]string{{rec.Key, rec.Value}},
		))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
