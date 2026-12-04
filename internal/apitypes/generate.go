// Package apitypes holds Go types and the strict server interface generated
// from api/openapi/skein.yaml. Run `make gen-go` after editing the spec.
package apitypes

//go:generate go tool oapi-codegen -config oapi.yaml ../../api/openapi/skein.yaml
