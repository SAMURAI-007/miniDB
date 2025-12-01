package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/spf13/cobra"

	"minidb/internal/storage"
)

var (
	bulkFile    string
	bulkWorkers int
)

var bulkUpsertCmd = &cobra.Command{
	Use:   "bulkupsert <KEY1> <VALUE1> [<KEY2> <VALUE2> ...]",
	Short: "Upsert multiple records at once",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args)%2 != 0 {
			return errors.New("key/value pairs must be even")
		}
		if len(args) == 0 && bulkFile == "" {
			return errors.New("provide inline key/value pairs or set --file")
		}
		if bulkWorkers < 1 {
			return errors.New("workers must be >= 1")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		db, err := getStore()
		if err != nil {
			return err
		}

		records, err := gatherRecords(args)
		if err != nil {
			return err
		}

		res, err := db.BulkUpsert(records)
		if err != nil {
			return err
		}

		rows := make([][]string, 0, len(res))
		for _, rec := range res {
			rows = append(rows, []string{rec.Key, rec.Value})
		}
		cmd.Print(formatTable([]string{"KEY", "VALUE"}, rows))
		return nil
	},
}

func init() {
	defaultWorkers := runtime.NumCPU()
	if defaultWorkers < 1 {
		defaultWorkers = 1
	}
	rootCmd.AddCommand(bulkUpsertCmd)
	bulkUpsertCmd.Flags().StringVarP(&bulkFile, "file", "f", "", "path to a file containing <KEY> <VALUE> per line")
	bulkUpsertCmd.Flags().IntVarP(&bulkWorkers, "workers", "w", defaultWorkers, "number of parser workers when using --file")
}

func gatherRecords(args []string) ([]storage.Record, error) {
	records := make([]storage.Record, 0, len(args)/2)
	for i := 0; i+1 < len(args); i += 2 {
		records = append(records, storage.Record{Key: args[i], Value: args[i+1]})
	}

	if bulkFile != "" {
		fileRecords, err := parseRecordsFromFile(bulkFile, bulkWorkers)
		if err != nil {
			return nil, err
		}
		records = append(records, fileRecords...)
	}

	if len(records) == 0 {
		return nil, errors.New("no records supplied")
	}
	return records, nil
}

func parseRecordsFromFile(path string, workers int) ([]storage.Record, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if workers < 1 {
		workers = 1
	}

	jobs := make(chan string, workers*2)
	results := make(chan storage.Record)
	errCh := make(chan error, 1)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case line, ok := <-jobs:
					if !ok {
						return
					}
					line = strings.TrimSpace(line)
					if line == "" || strings.HasPrefix(line, "#") {
						continue
					}
					fields := strings.Fields(line)
					if len(fields) < 2 {
						select {
						case errCh <- fmt.Errorf("invalid line: %s", line):
						default:
						}
						cancel()
						return
					}
					rec := storage.Record{
						Key:   fields[0],
						Value: strings.Join(fields[1:], " "),
					}
					select {
					case <-ctx.Done():
						return
					case results <- rec:
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

sendLoop:
	for scanner.Scan() {
		line := scanner.Text()
		select {
		case <-ctx.Done():
			break sendLoop
		case jobs <- line:
		}
	}
	close(jobs)

	if err := scanner.Err(); err != nil {
		cancel()
		return nil, err
	}

	records := make([]storage.Record, 0)
	for rec := range results {
		records = append(records, rec)
	}

	select {
	case err := <-errCh:
		if err != nil {
			return nil, err
		}
	default:
	}

	if len(records) == 0 {
		return nil, errors.New("no valid records parsed from file")
	}
	return records, nil
}
