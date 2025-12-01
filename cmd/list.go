package cmd

import "github.com/spf13/cobra"

var listCmd = &cobra.Command{
	Use:   "list [KEY ...]",
	Short: "List all records or a subset of keys",
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := getStore()
		if err != nil {
			return err
		}

		records, err := db.List(args...)
		if err != nil {
			return err
		}

		rows := make([][]string, 0, len(records))
		for _, rec := range records {
			rows = append(rows, []string{rec.Key, rec.Value})
		}
		if len(rows) == 0 {
			cmd.Println("EMPTY")
			return nil
		}
		cmd.Print(formatTable([]string{"KEY", "VALUE"}, rows))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
