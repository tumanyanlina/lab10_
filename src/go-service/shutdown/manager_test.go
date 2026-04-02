package shutdown

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestManager_RegisterAndShutdownSuccess(t *testing.T) {
	t.Parallel()

	var count int32
	m := NewManager()
	m.Register("a", func(ctx context.Context) error {
		atomic.AddInt32(&count, 1)
		return nil
	})
	m.Register("b", func(ctx context.Context) error {
		atomic.AddInt32(&count, 1)
		return nil
	})
	m.Register("c", func(ctx context.Context) error {
		atomic.AddInt32(&count, 1)
		return nil
	})

	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if atomic.LoadInt32(&count) != 3 {
		t.Fatalf("expected 3 hook calls, got %d", count)
	}
}

func TestManager_ShutdownWithError(t *testing.T) {
	t.Parallel()

	var count int32
	m := NewManager()
	m.Register("first", func(ctx context.Context) error {
		atomic.AddInt32(&count, 1)
		return errors.New("first failed")
	})
	m.Register("second", func(ctx context.Context) error {
		atomic.AddInt32(&count, 1)
		return nil
	})
	m.Register("third", func(ctx context.Context) error {
		atomic.AddInt32(&count, 1)
		return nil
	})

	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("expected nil error (hooks continue after failure), got %v", err)
	}
	if atomic.LoadInt32(&count) != 3 {
		t.Fatalf("expected all 3 hooks to run, got %d", count)
	}
}

func TestManager_ShutdownWithTimeout(t *testing.T) {
	t.Parallel()

	m := NewManager()
	m.Register("slow", func(ctx context.Context) error {
		select {
		case <-time.After(2 * time.Second):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err := m.Shutdown(ctx)
	if err == nil {
		t.Fatal("expected context error from Shutdown")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestManager_ShutdownEmpty(t *testing.T) {
	t.Parallel()

	m := NewManager()
	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown with no hooks: %v", err)
	}
}

func TestManager_ShutdownOrder(t *testing.T) {
	t.Parallel()

	var mark int32
	m := NewManager()
	m.Register("1", func(ctx context.Context) error {
		if atomic.LoadInt32(&mark) != 0 {
			t.Errorf("hook 1: expected mark 0, got %d", atomic.LoadInt32(&mark))
		}
		atomic.StoreInt32(&mark, 1)
		return nil
	})
	m.Register("2", func(ctx context.Context) error {
		if atomic.LoadInt32(&mark) != 1 {
			t.Errorf("hook 2: expected mark 1, got %d", atomic.LoadInt32(&mark))
		}
		atomic.StoreInt32(&mark, 2)
		return nil
	})
	m.Register("3", func(ctx context.Context) error {
		if atomic.LoadInt32(&mark) != 2 {
			t.Errorf("hook 3: expected mark 2, got %d", atomic.LoadInt32(&mark))
		}
		atomic.StoreInt32(&mark, 3)
		return nil
	})

	if err := m.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if atomic.LoadInt32(&mark) != 3 {
		t.Fatalf("expected final mark 3, got %d", atomic.LoadInt32(&mark))
	}
}
