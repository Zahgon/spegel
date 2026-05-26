package oci

import (
	"net/url"
	"regexp"
)

var (
	wildcardRegistries  = []string{"_default", "*"}
	wildcardRegistryURL = url.URL{Host: wildcardRegistries[0]}
)

type Filter interface {
	Matches(ref Reference) bool
}

var _ Filter = RegexFilter{}

type RegexFilter struct {
	Regex *regexp.Regexp
}

func (f RegexFilter) Matches(ref Reference) bool {
	_ = "STUB: not implemented"
	// The reference if converted to a string in the format of registry/repository[:tag].
	return false
}

type RegistryWhitelistFilter struct {
	Whitelist []string
}

func (f RegistryWhitelistFilter) Matches(ref Reference) bool {
	_ = "STUB: not implemented"
	return false
}

// MatchesFilter returns true if the reference matches any of the regexes.
func MatchesFilter(ref Reference, filters []Filter) bool { _ = "STUB: not implemented"; return false }

// FilterForMirroredRegistries returns a filter that matches only to the registries that have been configured to be mirrored.
// If the slice is empty or contains a wildcard registry nil will be returned as no registry should be filtered.
func FilterForMirroredRegistries(mirroredRegistries []string) (*RegistryWhitelistFilter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// No registry filter when wildcard is part of mirrored registries.

func parseRegistries(registries []string, allowWildcard bool) ([]url.URL, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func validateRegistryURL(u *url.URL) error { _ = "STUB: not implemented"; return nil }
