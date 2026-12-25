package helper

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// Listen opens the window on a port, and the app on the next one. If the port
// is not free, it tries others.
func (h *Helper) Listen(ctx context.Context, port int) error {
	for try := range 40 {
		a, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port+2*try))
		if err != nil {
			continue
		}
		b, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port+2*try+1))
		if err != nil {
			a.Close()
			continue
		}
		h.win.Port, h.app.Port = port+2*try, port+2*try+1
		h.appURL = fmt.Sprintf("http://localhost:%d", h.app.Port)
		for l, s := range map[net.Listener]http.Handler{a: h.win, b: h.app} {
			srv := &http.Server{Handler: s, ReadHeaderTimeout: 10 * time.Second}
			go srv.Serve(l)
			context.AfterFunc(ctx, func() { srv.Close() })
		}
		return nil
	}
	return fmt.Errorf("no free port near %d. Use -port", port)
}
