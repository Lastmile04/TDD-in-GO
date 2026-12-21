package sync

import "sync"

// Counter will increment a number
type Counter struct {
	mu    sync.Mutex
	value int
}

// returns a new Counter
func NewCounter() *Counter {
	return &Counter{}
}

// Counter increments teh value with mutex lock/Unlock
func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

// Value returns concurrent count
func (c *Counter) Value() int {
	return c.value
}
