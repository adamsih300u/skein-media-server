// Package apitypes holds Go types generated from api/openapi/skein.yaml.
// Run `make gen-go` after editing the spec.
package apitypes

//go:generate go tool oapi-codegen -generate types -package apitypes -o types.gen.go ../../api/openapi/skein.yaml
