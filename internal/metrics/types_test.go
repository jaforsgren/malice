package metrics

import (
	"sync"
	"testing"
)

func TestCounter(t *testing.T) {
	c := &Counter{}

	if got := c.Get(); got != 0 {
		t.Errorf("initial value = %d, want 0", got)
	}

	c.Inc()
	if got := c.Get(); got != 1 {
		t.Errorf("after Inc() = %d, want 1", got)
	}

	c.Add(5)
	if got := c.Get(); got != 6 {
		t.Errorf("after Add(5) = %d, want 6", got)
	}

	c.Reset()
	if got := c.Get(); got != 0 {
		t.Errorf("after Reset() = %d, want 0", got)
	}
}

func TestCounterConcurrent(t *testing.T) {
	c := &Counter{}
	var wg sync.WaitGroup
	n := 1000
	goroutines := 10

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < n; j++ {
				c.Inc()
			}
		}()
	}

	wg.Wait()

	expected := int64(n * goroutines)
	if got := c.Get(); got != expected {
		t.Errorf("concurrent Inc() = %d, want %d", got, expected)
	}
}

func TestGauge(t *testing.T) {
	g := &Gauge{}

	g.Set(10)
	if got := g.Get(); got != 10 {
		t.Errorf("after Set(10) = %d, want 10", got)
	}

	g.Inc()
	if got := g.Get(); got != 11 {
		t.Errorf("after Inc() = %d, want 11", got)
	}

	g.Dec()
	if got := g.Get(); got != 10 {
		t.Errorf("after Dec() = %d, want 10", got)
	}

	g.Add(5)
	if got := g.Get(); got != 15 {
		t.Errorf("after Add(5) = %d, want 15", got)
	}

	g.Add(-3)
	if got := g.Get(); got != 12 {
		t.Errorf("after Add(-3) = %d, want 12", got)
	}

	g.Reset()
	if got := g.Get(); got != 0 {
		t.Errorf("after Reset() = %d, want 0", got)
	}
}

func TestLabeledCounter(t *testing.T) {
	lc := NewLabeledCounter()

	lc.Inc("label1")
	lc.Inc("label1")
	lc.Inc("label2")

	if got := lc.Get("label1"); got != 2 {
		t.Errorf("label1 = %d, want 2", got)
	}

	if got := lc.Get("label2"); got != 1 {
		t.Errorf("label2 = %d, want 1", got)
	}

	if got := lc.Get("nonexistent"); got != 0 {
		t.Errorf("nonexistent = %d, want 0", got)
	}

	all := lc.GetAll()
	if len(all) != 2 {
		t.Errorf("GetAll() length = %d, want 2", len(all))
	}

	lc.Add("label3", 10)
	if got := lc.Get("label3"); got != 10 {
		t.Errorf("label3 = %d, want 10", got)
	}

	lc.Reset()
	all = lc.GetAll()
	if len(all) != 0 {
		t.Errorf("after Reset(), GetAll() length = %d, want 0", len(all))
	}
}

func TestLabeledCounterConcurrent(t *testing.T) {
	lc := NewLabeledCounter()
	var wg sync.WaitGroup
	n := 1000
	goroutines := 10

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			label := "label"
			for j := 0; j < n; j++ {
				lc.Inc(label)
			}
		}(i)
	}

	wg.Wait()

	expected := int64(n * goroutines)
	if got := lc.Get("label"); got != expected {
		t.Errorf("concurrent Inc() = %d, want %d", got, expected)
	}
}

func TestLabeledGauge(t *testing.T) {
	lg := NewLabeledGauge()

	lg.Set("gauge1", 10)
	if got := lg.Get("gauge1"); got != 10 {
		t.Errorf("gauge1 = %d, want 10", got)
	}

	lg.Inc("gauge1")
	if got := lg.Get("gauge1"); got != 11 {
		t.Errorf("after Inc() = %d, want 11", got)
	}

	lg.Dec("gauge1")
	if got := lg.Get("gauge1"); got != 10 {
		t.Errorf("after Dec() = %d, want 10", got)
	}

	lg.Dec("nonexistent")
	if got := lg.Get("nonexistent"); got != 0 {
		t.Errorf("nonexistent after Dec() = %d, want 0", got)
	}

	all := lg.GetAll()
	if len(all) != 1 {
		t.Errorf("GetAll() length = %d, want 1", len(all))
	}

	lg.Reset()
	all = lg.GetAll()
	if len(all) != 0 {
		t.Errorf("after Reset(), GetAll() length = %d, want 0", len(all))
	}
}
