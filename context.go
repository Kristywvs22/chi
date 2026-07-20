// context.go

type Context struct {
    //... other fields
    RouteParams *RouteParams
}

type RouteParams struct {
    Keys   []string
    Values []string
}

func (c *Context) Reset() {
    if c.RouteParams!= nil {
        c.RouteParams.Keys = c.RouteParams.Keys[:0]
        c.RouteParams.Values = c.RouteParams.Values[:0]
    } else {
        c.RouteParams = &RouteParams{}
    }
}