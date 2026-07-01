package main

type contextKey string

const (
	isAuthenticatedContextKey = contextKey("isAuthenticated")
	traceContextKey           = contextKey("trace-context")
)
