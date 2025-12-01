package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/spf13/cobra"

	"minidb/internal/storage"
)

var (
	dataFile string
	store    *storage.Store
	once     sync.Once
	initErr  error
)

var rootCmd = &cobra.Command{
	Use:   "minidb",
	Short: "minidb is a tiny file-backed database for key/value records",
	Long: `minidb (ديتابيس بچه) is a Cobra-based CLI that manages
key/value records stored in a JSON file. It supports CRUD, listing,
bulk upserts, and fast counts without relying on external databases.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		once.Do(func() {
			path := dataFile
			if path == "" {
				path = filepath.Join("data", "minidb.json")
			}
			store, initErr = storage.NewStore(path)
		})
		return initErr
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dataFile, "data-file", filepath.Join("data", "minidb.json"), "path to the data file")
}

func getStore() (*storage.Store, error) {
	once.Do(func() {
		path := dataFile
		if path == "" {
			path = filepath.Join("data", "minidb.json")
		}
		store, initErr = storage.NewStore(path)
	})
	return store, initErr
}

func formatTable(headers []string, rows [][]string) string {
	result := ""
	result += strings.Join(headers, " ") + "\n"
	for _, row := range rows {
		result += strings.Join(row, " ") + "\n"
	}
	return result
}

func resetStore() {
	once = sync.Once{}
	store = nil
	initErr = nil
}
