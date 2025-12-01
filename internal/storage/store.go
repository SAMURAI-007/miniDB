package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/gofrs/flock"
)

var (
	ErrNotFound = errors.New("record not found")
)

type Record struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Store struct {
	mu       sync.RWMutex
	filePath string
	data     map[string]string
	fileLock *flock.Flock
}

func NewStore(filePath string) (*Store, error) {
	s := &Store{
		filePath: filePath,
		data:     make(map[string]string),
		fileLock: flock.New(filePath + ".lock"),
	}

	if err := s.bootstrap(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) bootstrap() error {
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := os.Stat(s.filePath); errors.Is(err, os.ErrNotExist) {
		s.data = make(map[string]string)
		return s.persistLocked()
	} else if err != nil {
		return err
	}

	return s.refreshLocked()
}

func (s *Store) readFromDiskLockedUnsafe() error {
	bytes, err := os.ReadFile(s.filePath)
	if errors.Is(err, os.ErrNotExist) {
		s.data = make(map[string]string)
		return nil
	}
	if err != nil {
		return err
	}
	if len(bytes) == 0 {
		s.data = make(map[string]string)
		return nil
	}

	var records []Record
	if err := json.Unmarshal(bytes, &records); err != nil {
		return fmt.Errorf("decode db file: %w", err)
	}
	fresh := make(map[string]string, len(records))
	for _, rec := range records {
		fresh[rec.Key] = rec.Value
	}
	s.data = fresh
	return nil
}

func (s *Store) writeToDiskLockedUnsafe() error {
	records := make([]Record, 0, len(s.data))
	for k, v := range s.data {
		records = append(records, Record{Key: k, Value: v})
	}

	bytes, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}

	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, bytes, 0o644); err != nil {
		return err
	}

	return os.Rename(tmp, s.filePath)
}

func (s *Store) persistLocked() error {
	return s.withFileLock("write", s.writeToDiskLockedUnsafe)
}

func (s *Store) Upsert(key, value string) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var rec Record
	err := s.mutateLocked("upsert", func() error {
		s.data[key] = value
		rec = Record{Key: key, Value: value}
		return nil
	})
	if err != nil {
		return Record{}, err
	}
	return rec, nil
}

func (s *Store) BulkUpsert(records []Record) ([]Record, error) {
	if len(records) == 0 {
		return nil, errors.New("no records supplied")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.mutateLocked("bulk upsert", func() error {
		for _, rec := range records {
			s.data[rec.Key] = rec.Value
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return records, nil
}

func (s *Store) Get(key string) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.refreshLocked(); err != nil {
		return Record{}, err
	}

	value, ok := s.data[key]
	if !ok {
		return Record{}, ErrNotFound
	}
	return Record{Key: key, Value: value}, nil
}

func (s *Store) Delete(key string) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var deleted Record
	err := s.mutateLocked("delete", func() error {
		value, ok := s.data[key]
		if !ok {
			return ErrNotFound
		}
		deleted = Record{Key: key, Value: value}
		delete(s.data, key)
		return nil
	})
	if err != nil {
		return Record{}, err
	}
	return deleted, nil
}

func (s *Store) List(keys ...string) ([]Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.refreshLocked(); err != nil {
		return nil, err
	}

	result := make([]Record, 0)
	if len(keys) == 0 {
		allKeys := make([]string, 0, len(s.data))
		for k := range s.data {
			allKeys = append(allKeys, k)
		}
		sort.Strings(allKeys)
		for _, k := range allKeys {
			result = append(result, Record{Key: k, Value: s.data[k]})
		}
	} else {
		for _, key := range keys {
			if value, ok := s.data[key]; ok {
				result = append(result, Record{Key: key, Value: value})
			}
		}
	}
	return result, nil
}

func (s *Store) Count() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.refreshLocked(); err != nil {
		return 0, err
	}
	return len(s.data), nil
}

func (s *Store) withFileLock(action string, fn func() error) error {
	if s.fileLock == nil {
		return fn()
	}
	if err := s.fileLock.Lock(); err != nil {
		return fmt.Errorf("lock database file for %s: %w", action, err)
	}
	defer s.fileLock.Unlock()
	return fn()
}

func (s *Store) refreshLocked() error {
	return s.withFileLock("read", s.readFromDiskLockedUnsafe)
}

func (s *Store) mutateLocked(action string, mutator func() error) error {
	return s.withFileLock(action, func() error {
		if err := s.readFromDiskLockedUnsafe(); err != nil {
			return err
		}
		if err := mutator(); err != nil {
			return err
		}
		return s.writeToDiskLockedUnsafe()
	})
}
