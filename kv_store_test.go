package main

import (
	"reflect"
	"testing"
)

func assertEqual(t *testing.T, actual, expected any, msg string) {
	t.Helper()
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("%s: got %v (%T), want %v (%T)", msg, actual, actual, expected, expected)
	}
}

func assertError(t *testing.T, err error, expectedErrorMsg string, msg string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected an error, but got nil", msg)
	}
	if expectedErrorMsg != "" && err.Error() != expectedErrorMsg {
		t.Errorf("%s: expected error message '%s', got '%s'", msg, expectedErrorMsg, err.Error())
	}
}

func assertNoError(t *testing.T, err error, msg string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: got an unexpected error: %v", msg, err)
	}
}

func TestNewKVStore(t *testing.T) {
	t.Run("Default Config", func(t *testing.T) {
		config := Config{}
		store := NewKVStore(config)

		if store == nil {
			t.Fatal("NewKVStore should not return nil")
		}
		assertEqual(t, store.config, config, "Config should be set correctly")
		assertEqual(t, len(store.values), 0, "Values map should be empty initially")
	})

	t.Run("Custom Config", func(t *testing.T) {
		config := Config{history: 10, index: true, defaultValue: "default", ttl: 3600}
		store := NewKVStore(config)

		if store == nil {
			t.Fatal("NewKVStore should not return nil")
		}
		assertEqual(t, store.config, config, "Config should be set correctly")
		assertEqual(t, len(store.values), 0, "Values map should be empty initially")
	})
}

func TestKVStoreInsert(t *testing.T) {
	t.Run("Basic Insert", func(t *testing.T) {
		config := Config{history: 5}
		store := NewKVStore(config)

		err := store.insert("name", "jack")
		assertNoError(t, err, "Insert name")
		assertEqual(t, store.get("name"), "jack", "Value after basic insert")
	})

	t.Run("Insert with history 0", func(t *testing.T) {
		config := Config{history: 0}
		store := NewKVStore(config)

		store.insert("key", "value1")
		store.insert("key", "value2")
		store.insert("key", "value3")
		assertEqual(t, store.get("key"), "value3", "Only last value should be kept with history 0")
		assertEqual(t, len(store.values["key"]), 1, "History length should be 1 with history 0")
	})

	t.Run("Insert with history 1", func(t *testing.T) {
		config := Config{history: 1}
		store := NewKVStore(config)

		store.insert("key", "value1")
		store.insert("key", "value2")
		store.insert("key", "value3")
		assertEqual(t, store.get("key"), "value3", "Only last value should be kept with history 1")
		assertEqual(t, len(store.values["key"]), 1, "History length should be 1 with history 1")
	})

	t.Run("Insert with history N (e.g., 3)", func(t *testing.T) {
		config := Config{history: 3}
		store := NewKVStore(config)

		store.insert("key", "v1")
		store.insert("key", "v2")
		store.insert("key", "v3")
		assertEqual(t, store.get("key"), "v3", "Latest value after 3 inserts")
		assertEqual(t, len(store.values["key"]), 3, "History length should be 3")

		store.insert("key", "v4") // Exceeds history
		assertEqual(t, store.get("key"), "v4", "Latest value after exceeding history")
		assertEqual(t, len(store.values["key"]), 3, "History length should still be 3")
		assertEqual(t, store.values["key"][0], "v2", "Oldest value should be removed")
		assertEqual(t, store.values["key"][1], "v3", "Middle value should remain")
		assertEqual(t, store.values["key"][2], "v4", "Newest value should be added")
	})

	t.Run("Insert multiple keys", func(t *testing.T) {
		config := Config{history: 2}
		store := NewKVStore(config)

		store.insert("key1", "val1_1")
		store.insert("key1", "val1_2")
		store.insert("key2", "val2_1")

		assertEqual(t, store.get("key1"), "val1_2", "Key1 latest value")
		assertEqual(t, store.get("key2"), "val2_1", "Key2 latest value")
		assertEqual(t, len(store.values["key1"]), 2, "Key1 history length")
		assertEqual(t, len(store.values["key2"]), 1, "Key2 history length")
	})
}

func TestKVStoreGet(t *testing.T) {
	// Existing subtest
	t.Run("Basic Insert and Get", func(t *testing.T) {
		config := Config{history: 5}
		store := NewKVStore(config)

		err := store.insert("name", "jack")
		assertNoError(t, err, "Insert name")

		actual := store.get("name")
		assertEqual(t, actual, "jack", "name value after insert")
	})

	t.Run("Get non-existent key", func(t *testing.T) {
		config := Config{history: 5}
		store := NewKVStore(config)

		actual := store.get("nonexistent")
		assertEqual(t, actual, nil, "Getting non-existent key should return nil")
	})

	t.Run("Get key with empty history (after rollback)", func(t *testing.T) {
		config := Config{history: 1}
		store := NewKVStore(config)
		store.insert("key", "value1")
		store.rollback("key")
		assertEqual(t, store.get("key"), nil, "Get should return nil after rollback makes history empty")
	})
}

func TestKVStoreRollback(t *testing.T) {
	t.Run("Basic Rollback", func(t *testing.T) {
		config := Config{history: 5}
		store := NewKVStore(config)

		store.insert("key", "v1")
		store.insert("key", "v2")
		store.insert("key", "v3")

		actual := store.rollback("key")
		assertEqual(t, actual, "v2", "Rollback should return previous value")
		assertEqual(t, store.get("key"), "v2", "Get should return v2 after rollback")
		assertEqual(t, len(store.values["key"]), 2, "History length should be 2 after rollback")

		actual = store.rollback("key")
		assertEqual(t, actual, "v1", "Rollback should return v1")
		assertEqual(t, store.get("key"), "v1", "Get should return v1 after second rollback")
		assertEqual(t, len(store.values["key"]), 1, "History length should be 1 after second rollback")
	})

	t.Run("Rollback until empty", func(t *testing.T) {
		config := Config{history: 5}
		store := NewKVStore(config)

		store.insert("key", "v1")
		store.insert("key", "v2")

		store.rollback("key") // v1
		store.rollback("key") // nil

		assertEqual(t, store.get("key"), nil, "Get should return nil after all values rolled back")
		_, ok := store.values["key"]
		assertEqual(t, ok, false, "Key should be removed from map after all values rolled back")
	})

	t.Run("Rollback non-existent key", func(t *testing.T) {
		config := Config{history: 5}
		store := NewKVStore(config)

		actual := store.rollback("nonexistent")
		assertEqual(t, actual, nil, "Rollback on non-existent key should return nil")
		// No error expected, as per current implementation
	})

	t.Run("Rollback with history 0", func(t *testing.T) {
		config := Config{history: 0}
		store := NewKVStore(config)

		store.insert("key", "v1")
		store.insert("key", "v2") // Only v2 is kept

		actual := store.rollback("key")
		assertEqual(t, actual, nil, "Rollback with history 0 should return nil")
		assertEqual(t, store.get("key"), nil, "Get should return nil after rollback with history 0")
		_, ok := store.values["key"]
		assertEqual(t, ok, false, "Key should be removed from map after rollback with history 0")
	})
}

func TestKVStoreRemove(t *testing.T) {
	t.Run("Basic Remove ", func(t *testing.T) {
		config := Config{history: 5}
		store := NewKVStore(config)

		store.insert("key", "value1")
		assertEqual(t, store.get("key"), "value1", "Value should be present before remove")

		store.remove("key")

		_, ok := store.values["key"]
		assertEqual(t, ok, false, "Key doesnt exist")
	})

	t.Run("Remove non-existent key", func(t *testing.T) {
		config := Config{history: 5}
		store := NewKVStore(config)

		store.remove("nonexistent") // Should do nothing
		assertEqual(t, store.get("nonexistent"), nil, "Removing non-existent key should not cause issues")
	})
}
