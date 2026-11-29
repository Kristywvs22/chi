package chi

import "sync"

// RouteParams holds URL parameter keys and values.
type RouteParams struct {
	Keys   []string
	Values []string
}

// Context holds request‑scoped routing information.
// In the real chi library this struct contains many more fields,
// but for the purpose of fixing the parameter‑leak bug we only
// need the URLParams slice handling.
type Context struct {
	URLParams RouteParams
	// other routing state omitted for brevity
}

// Reset clears all routing state, ensuring that no stale
// URL parameters remain when the Context is returned to a sync.Pool.
func (c *Context) Reset() {
	// Zero out the underlying slice elements to avoid retaining
	// references to previous strings (helps GC and prevents accidental leaks).
	for i := range c.URLParams.Keys {
		c.URLParams.Keys[i] = ""
	}
	for i := range c.URLParams.Values {
		c.URLParams.Values[i] = ""
	}
	// Truncate the slices to length zero while keeping capacity.
	c.URLParams.Keys = c.URLParams.Keys[:0]
	c.URLParams.Values = c.URLParams.Values[:0]
}

// contextPool is the internal pool used by chi to recycle Context objects.
var contextPool = sync.Pool{
	New: func() interface{} {
		return &Context{}
	},
}

// GetContext retrieves a *Context from the pool.
func GetContext() *Context {
	return contextPool.Get().(*Context)
}

// PutContext returns a *Context to the pool after resetting it.
func PutContext(c *Context) {
	c.Reset()
	contextPool.Put(c)
}