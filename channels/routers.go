package channels

import (
	"sync"
)

type destinationsMap[T any] map[string]chan T
type Router[T any] func(v T) string

type IChanRouter[T any] interface {
	// Registers handler for a destination channel choosed when router returns corresponding ID. New goroutine with receive loop for a destination with a handler is started automatically for an active router. If there is destination channel under passed ID already, it will be unregistered. Register is concurrency safe. To close the destination channel and terminate running goroutine, use Unregister - destination under specified ID would be excluded from the routing process.
	Register(id string, destination chan T, handler func(v T))
	// Exclude destination under specified ID from the routing process. Destination channel will be closed and it's running goroutine with receive loop terminated afterwards. If there is no destination for a passed ID, Unregister is no-op. It's concurrency safe.
	Unregister(id string)
}

// Establish new router with a goroutine to receive values from the source and to route them based on destination channel ID returned from the router. In case of an empty string or invalid ID, no routing will be performed and receive loop will silently progress to the next iteration - this is intentional so as not to cause panic in case there would be call of Unregister from another goroutine in meanwhile, and to prevent deadlocks, since router can call Register or Unregister and lock during it's execution. To terminate the receive loop of the source and router as the whole - with all destinations and their respective goroutines -, simply close the source channel.
func NewChanRouter[T any](source <-chan T, router Router[T]) IChanRouter[T] {
	r := &chanRouter[T]{destinations: make(destinationsMap[T])}

	go func() {
		for v := range source {
			id := router(v)

			r.mu.Lock()
			dst, found := r.destinations[id]

			if found {
				dst <- v
			}

			r.mu.Unlock()
		}

		r.mu.Lock()

		for _, ch := range r.destinations {
			close(ch)
		}

		clear(r.destinations)
		r.closed = true
		r.mu.Unlock()
	}()

	return r
}

type chanRouter[T any] struct {
	mu           sync.Mutex
	destinations destinationsMap[T]
	closed       bool
}

// Registers handler for a destination channel choosed when router returns corresponding ID. New goroutine with receive loop for a destination with a handler is started automatically for an active router. If there is destination channel under passed ID already, it will be unregistered. Register is concurrency safe. To close the destination channel and terminate running goroutine, use Unregister - destination under specified ID would be excluded from the routing process.
func (r *chanRouter[T]) Register(id string, destination chan T, handler func(v T)) {
	r.Unregister(id)
	r.mu.Lock()

	if !r.closed {
		r.destinations[id] = destination

		go func() {
			for v := range destination {
				handler(v)
			}
		}()
	}

	r.mu.Unlock()
}

// Exclude destination under specified ID from the routing process. Destination channel will be closed and it's running goroutine with receive loop terminated afterwards. If there is no destination for a passed ID, Unregister is no-op. It's concurrency safe.
func (r *chanRouter[T]) Unregister(id string) {
	r.mu.Lock()
	ch, registered := r.destinations[id]
	delete(r.destinations, id)

	if registered {
		close(ch)
	}

	r.mu.Unlock()
}
