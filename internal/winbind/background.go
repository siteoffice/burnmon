package winbind

import "log"

// backgroundReply is what Background hands to the page's resolver.
type backgroundReply struct {
	Value any    `json:"value"`
	Error string `json:"error,omitempty"`
}

// Background runs fn off the window thread and returns at once. A binding runs
// on the window thread, so work that takes seconds there freezes the window.
// The answer goes to window.<resolver>(key, {value, error}).
func Background(dispatch func(func()), eval func(string), resolver, key string, fn func() (any, error)) {
	go func() {
		v, err := fn()
		r := backgroundReply{Value: v}
		if err != nil {
			r.Error = err.Error()
		}
		js, err := AsyncResolveJS(resolver, key, r)
		if err != nil {
			log.Println(resolver+": encode the answer:", err)
			return
		}
		dispatch(func() { eval(js) })
	}()
}
