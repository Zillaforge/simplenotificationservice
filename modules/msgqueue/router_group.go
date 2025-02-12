package msgqueue

type IRoutes interface {
	Use(HandlerFunc)
	EndRoute(int, ...HandlerFunc)
}

// HandlerFunc defines the handler used by gin middleware as return value.
type HandlerFunc func(*Context) error

// HandlersChain defines a HandlerFunc array.
type HandlersChain []HandlerFunc

type RouterGroup struct {
	handlers  HandlersChain
	endRoutes map[EndRouteKey][]HandlerFunc
}

func (group *RouterGroup) Use(middleware HandlerFunc) {
	group.handlers = append(group.handlers, middleware)
}

func (group *RouterGroup) EndRoute(key int, handler ...HandlerFunc) {
	group.endRoutes[EndRouteKey(key)] = handler
}
