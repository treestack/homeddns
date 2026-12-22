// Package providers decides which DNS providers are part of a build. Each
// provider has one file here that imports its package under a build tag:
// a default build includes all providers; a build with
// -tags single_provider,<name> includes only the named one.
package providers
