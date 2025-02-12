package msgqueue

import "pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/common"

type Engine struct {
	RouterGroup
}

func NewEngine() *Engine {
	return &Engine{
		RouterGroup: RouterGroup{
			endRoutes: make(map[EndRouteKey][]HandlerFunc),
		},
	}
}

func (e *Engine) iterate(c *Context) {
	var err error
	for _, hdr := range e.handlers {
		if err = hdr(c); err != nil {
			break
		}
	}
}

func (e *Engine) execEndRoute(c *Context) (err error) {
	for subID, erk := range c.EndRouteMap {
		c.target = subID
		if fns, exist := e.endRoutes[erk]; exist {
			for _, fn := range fns {
				if err = fn(c); err != nil {
					break
				}
			}
		}
	}
	return err
}

func (e *Engine) Consume() func(common.Headers, common.Body) error {
	// Auto-Add Execute End-Route
	e.Use(e.execEndRoute)
	return func(header common.Headers, body common.Body) error {
		c := &Context{
			EndRouteMap: make(map[string]EndRouteKey),
			RawHeader:   header,
			RawBody:     body,
		}
		e.iterate(c)
		return nil
	}
}
