package main

import "net/http"

func newRouter(cfg *apiConfig) http.Handler {
	mux := http.NewServeMux()
	for _, rt := range cfg.routes() {
		mux.HandleFunc(rt.method+" "+rt.pattern, rt.handler)
	}

	handler := middlewareBodyLimit(maxRequestBodyBytes, mux)
	handler = cfg.middlewareRateLimit(handler)
	handler = middlewareRecoverer(handler)
	handler = cfg.middlewareLogger(handler)
	handler = middlewareRequestID(handler)
	return middlewareSecurityHeaders(handler)
}
