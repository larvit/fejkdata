package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/larvit/fejkdata"
)

// parseEmit reads --emit's <template>=<count>, or <template>=<count>/<parent> for count records
// per row of parent. A bench of four readers seated as the README's audience chose the slash, three
// to one, over a --per flag, <parent>*<count> and a key in the template. It reads as a rate, and it
// keeps the count and what it counts in one argument. The choice is valid while a template's name
// holds no slash. In a template the count is an entry's "repeat" and the parent its "per".
func parseEmit(v string) (fejkdata.Emit, error) {
	template, count, counted := strings.Cut(v, "=")
	if template == "" {
		return fejkdata.Emit{}, fmt.Errorf("--emit needs <template>=<count>, got %q", v)
	}
	if !counted {
		return fejkdata.Emit{}, fmt.Errorf("--emit %s gives no count; write --emit %s=<count>", v, v)
	}
	count, per, perParent := strings.Cut(count, "/")
	n, err := parseRowCount(count)
	if err != nil {
		return fejkdata.Emit{}, named("--emit "+template, err)
	}
	if perParent && per == "" {
		return fejkdata.Emit{}, fmt.Errorf("--emit %s names no template after the slash; write --emit %s<template> for %d records per row of that template, or --emit %s=%d", v, v, n, template, n)
	}
	return fejkdata.Emit{Template: template, Count: n, Per: per}, nil
}

// emptyNameError rejects a target with no name on one side of a dot, such as auth. or .users,
// which would write the empty identifier "".
func emptyNameError(v, target string) error {
	if slices.Contains(strings.Split(target, "."), "") {
		return fmt.Errorf("--table %s leaves a name beside a dot empty; a target needs a name on each side of a dot, as in auth.users", v)
	}
	return nil
}
