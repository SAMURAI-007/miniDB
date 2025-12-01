package cmd

import "github.com/spf13/cobra"

var upsertCmd = &cobra.Command{
	Use:   "upsert <KEY> <VALUE>",
	Short: "Create or update a record",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := getStore()
		if err != nil {
			return err
		}
		rec, err := db.Upsert(args[0], args[1])
		if err != nil {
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
	rootCmd.AddCommand(upsertCmd)
}
