package storage

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "minidb.json")
	store, err := NewStore(path)
	require.NoError(t, err)
	return store
}

func requireCount(t *testing.T, store *Store, expected int) {
	t.Helper()
	count, err := store.Count()
	require.NoError(t, err)
	require.Equal(t, expected, count)
}

func TestStoreUpsertGetAndPersist(t *testing.T) {
	store := newTestStore(t)

	rec, err := store.Upsert("lang", "go")
	require.NoError(t, err)
	require.Equal(t, "lang", rec.Key)

	got, err := store.Get("lang")
	require.NoError(t, err)
	require.Equal(t, "go", got.Value)

	store2, err := NewStore(store.filePath)
	require.NoError(t, err)
	persisted, err := store2.Get("lang")
	require.NoError(t, err)
	require.Equal(t, "go", persisted.Value)
}

func TestStoreDeleteAndCount(t *testing.T) {
	store := newTestStore(t)

	_, err := store.Upsert("key", "value")
	require.NoError(t, err)
	requireCount(t, store, 1)

	rec, err := store.Delete("key")
	require.NoError(t, err)
	require.Equal(t, "key", rec.Key)

	requireCount(t, store, 0)
	_, err = store.Get("key")
	require.ErrorIs(t, err, ErrNotFound)
}

func TestStoreListSorted(t *testing.T) {
	store := newTestStore(t)
	_, err := store.Upsert("b", "2")
	require.NoError(t, err)
	_, err = store.Upsert("a", "1")
	require.NoError(t, err)

	records, err := store.List()
	require.NoError(t, err)
	require.Len(t, records, 2)
	require.Equal(t, "a", records[0].Key)
	require.Equal(t, "b", records[1].Key)
}

func TestStoreBulkUpsertAndMultiClientLocking(t *testing.T) {
	store := newTestStore(t)
	records := []Record{
		{Key: "k1", Value: "v1"},
		{Key: "k2", Value: "v2"},
	}
	_, err := store.BulkUpsert(records)
	require.NoError(t, err)

	other, err := NewStore(store.filePath)
	require.NoError(t, err)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			key := fmt.Sprintf("a-%d", idx)
			_, e := store.Upsert(key, "main")
			require.NoError(t, e)
		}(i)
		go func(idx int) {
			defer wg.Done()
			key := fmt.Sprintf("b-%d", idx)
			_, e := other.Upsert(key, "other")
			require.NoError(t, e)
		}(i)
	}
	wg.Wait()

	finalStore, err := NewStore(store.filePath)
	require.NoError(t, err)
	all, err := finalStore.List()
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(all), 22)
}
