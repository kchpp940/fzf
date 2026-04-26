package fzf

import "testing"

func TestChunkCache(t *testing.T) {
	cache := NewChunkCache()
	chunk1p := &Chunk{}
	chunk2p := &Chunk{count: chunkSize}
	bm1 := ChunkBitmap{1}
	bm2 := ChunkBitmap{1, 2}
	cache.Add(chunk1p, "foo", bm1, 1)
	cache.Add(chunk2p, "foo", bm1, 1)
	cache.Add(chunk2p, "bar", bm2, 2)

	{ // chunk1 is not full
		cached := cache.Lookup(chunk1p, "foo")
		if cached != nil {
			t.Error("Cached disabled for non-full chunks", cached)
		}
	}
	{
		cached := cache.Lookup(chunk2p, "foo")
		if cached == nil || cached[0] != 1 {
			t.Error("Expected bitmap cached", cached)
		}
	}
	{
		cached := cache.Lookup(chunk2p, "bar")
		if cached == nil || cached[1] != 2 {
			t.Error("Expected bitmap cached", cached)
		}
	}
	{
		cached := cache.Lookup(chunk1p, "foobar")
		if cached != nil {
			t.Error("Expected nil cached", cached)
		}
	}
}

func TestPreviewCacheBasic(t *testing.T) {
	cache := newPreviewCacheWithSize(10)

	if cache.MaxSize() != 10 {
		t.Errorf("Expected max size 10, got %d", cache.MaxSize())
	}

	if cache.Size() != 0 {
		t.Errorf("Expected size 0, got %d", cache.Size())
	}

	cache.Add("key1", []string{"line1", "line2"})

	if cache.Size() != 1 {
		t.Errorf("Expected size 1, got %d", cache.Size())
	}

	lines, ok := cache.Lookup("key1")
	if !ok {
		t.Error("Expected to find key1")
	}
	if len(lines) != 2 || lines[0] != "line1" || lines[1] != "line2" {
		t.Errorf("Expected [line1 line2], got %v", lines)
	}

	_, ok = cache.Lookup("key2")
	if ok {
		t.Error("Expected not to find key2")
	}
}

func TestPreviewCacheCapacity(t *testing.T) {
	cache := newPreviewCacheWithSize(3)

	cache.Add("key1", []string{"v1"})
	cache.Add("key2", []string{"v2"})
	cache.Add("key3", []string{"v3"})

	if cache.Size() != 3 {
		t.Errorf("Expected size 3, got %d", cache.Size())
	}

	cache.Add("key4", []string{"v4"})

	if cache.Size() != 3 {
		t.Errorf("Expected size 3 after adding key4, got %d", cache.Size())
	}

	_, ok := cache.Lookup("key1")
	if ok {
		t.Error("Expected key1 to be evicted")
	}

	_, ok = cache.Lookup("key2")
	if !ok {
		t.Error("Expected key2 to still be present")
	}
}

func TestPreviewCacheLRUOrder(t *testing.T) {
	cache := newPreviewCacheWithSize(3)

	cache.Add("key1", []string{"v1"})
	cache.Add("key2", []string{"v2"})
	cache.Add("key3", []string{"v3"})

	_, _ = cache.Lookup("key1")

	cache.Add("key4", []string{"v4"})

	_, ok := cache.Lookup("key2")
	if ok {
		t.Error("Expected key2 to be evicted (least recently used after key1 lookup)")
	}

	_, ok = cache.Lookup("key1")
	if !ok {
		t.Error("Expected key1 to still be present (was accessed)")
	}
}

func TestPreviewCacheClear(t *testing.T) {
	cache := newPreviewCacheWithSize(10)

	cache.Add("key1", []string{"v1"})
	cache.Add("key2", []string{"v2"})

	if cache.Size() != 2 {
		t.Errorf("Expected size 2, got %d", cache.Size())
	}

	cache.Clear()

	if cache.Size() != 0 {
		t.Errorf("Expected size 0 after clear, got %d", cache.Size())
	}

	_, ok := cache.Lookup("key1")
	if ok {
		t.Error("Expected key1 to be cleared")
	}
}

func TestPreviewCacheUpdateExisting(t *testing.T) {
	cache := newPreviewCacheWithSize(10)

	cache.Add("key1", []string{"v1", "v2"})

	cache.Add("key1", []string{"new_v1", "new_v2", "new_v3"})

	if cache.Size() != 1 {
		t.Errorf("Expected size 1 after update, got %d", cache.Size())
	}

	lines, ok := cache.Lookup("key1")
	if !ok {
		t.Error("Expected to find key1")
	}
	if len(lines) != 3 || lines[0] != "new_v1" || lines[1] != "new_v2" || lines[2] != "new_v3" {
		t.Errorf("Expected updated values, got %v", lines)
	}
}

func TestPreviewCacheEmptyKey(t *testing.T) {
	cache := newPreviewCacheWithSize(10)

	cache.Add("", []string{"v1"})

	if cache.Size() != 0 {
		t.Errorf("Expected size 0 after adding empty key, got %d", cache.Size())
	}

	_, ok := cache.Lookup("")
	if ok {
		t.Error("Expected not to find empty key")
	}
}

func TestPreviewCacheZeroSize(t *testing.T) {
	cache := newPreviewCacheWithSize(0)

	if cache.MaxSize() != 0 {
		t.Errorf("Expected max size 0, got %d", cache.MaxSize())
	}

	cache.Add("key1", []string{"v1"})

	if cache.Size() != 0 {
		t.Errorf("Expected size 0 for zero capacity cache, got %d", cache.Size())
	}

	_, ok := cache.Lookup("key1")
	if ok {
		t.Error("Expected not to find key1 in zero capacity cache")
	}
}

func TestPreviewCacheDefaultSize(t *testing.T) {
	cache := newPreviewCache()

	if cache.MaxSize() != defaultPreviewCacheSize {
		t.Errorf("Expected max size %d, got %d", defaultPreviewCacheSize, cache.MaxSize())
	}
}
