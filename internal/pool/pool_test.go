package pool

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testStruct — структура с Reset для тестов.
type testStruct struct {
	Value int
	Tags  []string
}

func (t *testStruct) Reset() {
	if t == nil {
		return
	}
	t.Value = 0
	t.Tags = t.Tags[:0]
}

func TestPool_GetPut(t *testing.T) {
	p := New(func() *testStruct {
		return &testStruct{}
	})

	obj := p.Get()
	require.NotNil(t, obj)
	obj.Value = 42
	obj.Tags = append(obj.Tags, "a", "b")

	p.Put(obj)

	obj2 := p.Get()
	require.NotNil(t, obj2)
	assert.Equal(t, 0, obj2.Value, "Value должен сброситься")
	assert.Empty(t, obj2.Tags, "Tags должен обрезаться")
}

func TestPool_Reuse(t *testing.T) {
	p := New(func() *testStruct {
		return &testStruct{}
	})

	obj := p.Get()
	obj.Value = 42
	p.Put(obj)

	obj2 := p.Get()
	assert.Equal(t, 0, obj2.Value, "Value должен сброситься")
}

func TestPool_NewFnCalled(t *testing.T) {
	var created int
	p := New(func() *testStruct {
		created++
		return &testStruct{}
	})

	_ = p.Get()
	_ = p.Get()
	assert.Equal(t, 2, created, "newFn вызвана для каждого Get при пустом пуле")
}

func TestPool_Concurrent(t *testing.T) {
	p := New(func() *testStruct {
		return &testStruct{}
	})

	errCh := make(chan error, 100)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			obj := p.Get()
			if obj.Value != 0 {
				errCh <- fmt.Errorf("value not reset: %d", obj.Value)
				return
			}
			if len(obj.Tags) != 0 {
				errCh <- fmt.Errorf("tags not reset: %v", obj.Tags)
				return
			}

			obj.Value = i
			obj.Tags = append(obj.Tags, "tag")
			p.Put(obj)
		}(i)
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Error(err)
	}
}
