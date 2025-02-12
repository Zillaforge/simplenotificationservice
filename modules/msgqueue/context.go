package msgqueue

import (
	"SimpleNotificationService/modules/msgqueue/operation"
	"sync"
	"time"
)

type EndRouteKey int

type Context struct {
	EndRouteMap map[string]EndRouteKey
	RawHeader   map[string]interface{}
	RawBody     []byte
	Header      operation.SNSHeader

	target string

	// This mutex protect Keys map
	mu sync.RWMutex

	// Keys is a key/value pair exclusively for the context of each request.
	Keys map[string]interface{}
}

// AddSubRoute add subscription routing map to EndRouteMap
func (c *Context) AddSubRoute(id string, key int) {
	c.EndRouteMap[id] = EndRouteKey(key)
}

// Set is used to store a new key/value pair exclusively for this context.
// It also lazy initializes  c.Keys if it was not used previously.
func (c *Context) Set(key string, value interface{}) {
	c.mu.Lock()
	if c.Keys == nil {
		c.Keys = make(map[string]interface{})
	}

	c.Keys[key] = value
	c.mu.Unlock()
}

func (c *Context) Get(key string) (value interface{}, exists bool) {
	c.mu.RLock()
	value, exists = c.Keys[key]
	c.mu.RUnlock()
	return
}

// MustGet returns the value for the given key if it exists, otherwise it panics.
func (c *Context) MustGet(key string) interface{} {
	if value, exists := c.Get(key); exists {
		return value
	}
	panic("Key \"" + key + "\" does not exist")
}

// GetString returns the value associated with the key as a string.
func (c *Context) GetString(key string) (s string) {
	if val, ok := c.Get(key); ok && val != nil {
		s, _ = val.(string)
	}
	return
}

// GetBool returns the value associated with the key as a boolean.
func (c *Context) GetBool(key string) (b bool) {
	if val, ok := c.Get(key); ok && val != nil {
		b, _ = val.(bool)
	}
	return
}

// GetInt returns the value associated with the key as an integer.
func (c *Context) GetInt(key string) (i int) {
	if val, ok := c.Get(key); ok && val != nil {
		i, _ = val.(int)
	}
	return
}

// SetTarget set target in context, the target should be subscription id.
func (c *Context) SetTarget(t string) {
	c.target = t
}

// GetTarget returns target which set in context, the target should be subscription id.
func (c *Context) GetTarget() string {
	return c.target
}

func (*Context) Deadline() (deadline time.Time, ok bool) {
	return
}

func (*Context) Done() <-chan struct{} {
	return nil
}

func (*Context) Err() error {
	return nil
}

func (*Context) Value(key interface{}) interface{} {
	return nil
}
