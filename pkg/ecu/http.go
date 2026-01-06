package ecu

import (
	"errors"

	"github.com/fluxorio/fluxor/pkg/core"
	"github.com/fluxorio/fluxor/pkg/web"
)

// httpServerWrapper wraps a web.Server to send signals to ECU on start/stop
// Car analogy: Wraps engine to send signals to ECU when engine starts/stops
type httpServerWrapper struct {
	web.Server
	ecu *ECU
}

// Start wraps the server Start() method to send signal to ECU
func (w *httpServerWrapper) Start() error {
	// Signal ECU that HTTP server is starting (before blocking call)
	// Note: Start() will block on ListenAndServe(), so we signal immediately
	w.ecu.signalHTTPServerStarted()
	
	// Call the underlying Start() which blocks until server stops
	err := w.Server.Start()
	return err
}

// Stop wraps the server Stop() method to send signal to ECU
func (w *httpServerWrapper) Stop() error {
	err := w.Server.Stop()
	if err == nil {
		// Signal ECU that HTTP server stopped
		w.ecu.signalHTTPServerStopped()
	}
	return err
}

// CreateHTTPServer creates an HTTP server and wraps it to send signals to ECU
func (e *ECU) CreateHTTPServer(gocmd core.GoCMD) (web.Server, error) {
	if gocmd == nil {
		return nil, errors.New("gocmd cannot be nil")
	}

	e.mu.RLock()
	addr := e.config.HTTPAddr
	e.mu.RUnlock()

	server := web.NewServer(gocmd, addr)

	// Wrap server to send signals to ECU
	wrapped := &httpServerWrapper{
		Server: server,
		ecu:    e,
	}

	return wrapped, nil
}

// CreateFastHTTPServer creates a FastHTTP server
// Note: FastHTTPServer is a concrete type that doesn't implement web.Server interface directly
// For signal support, applications should manually call ecu signal methods when starting/stopping
// or register the server and handle signals externally
func (e *ECU) CreateFastHTTPServer(gocmd core.GoCMD, config *web.FastHTTPServerConfig) (*web.FastHTTPServer, error) {
	if gocmd == nil {
		return nil, errors.New("gocmd cannot be nil")
	}

	if config == nil {
		e.mu.RLock()
		addr := e.config.HTTPAddr
		e.mu.RUnlock()
		config = web.DefaultFastHTTPServerConfig(addr)
	}

	server := web.NewFastHTTPServer(gocmd, config)

	// Note: FastHTTPServer signals would need to be handled manually or via wrapper
	// For now, return the server directly
	// Applications should call ecu.signalHTTPServerStarted()/Stopped() manually
	// or use a wrapper verticle that handles signals

	return server, nil
}

