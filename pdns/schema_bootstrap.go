//go:build goverter

package pdns

// During generation the real implementation is excluded by its build tag.
type schemaConverter struct{ converter }
