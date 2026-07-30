package chi

type Context struct {
	URLParams struct {
		Keys   []string
		Values []string
	}
}

func (c *Context) AddURLParam(key, value string) {
	c.URLParams.Keys = append(c.URLParams.Keys, key)
	c.URLParams.Values = append(c.URLParams.Values, value)
}
