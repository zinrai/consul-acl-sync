package main

import (
	"context"
	"fmt"
	"io"
)

func sync(ctx context.Context, c *consul, in io.Reader, out io.Writer, apply bool) (differs bool, err error) {
	desired, err := parseInput(in)
	if err != nil {
		return false, fmt.Errorf("standard input: %w", err)
	}
	changes, differs, err := compare(ctx, c, out, desired)
	if err != nil || !apply || len(changes) == 0 {
		return differs, err
	}
	if err := applyChanges(ctx, c, changes); err != nil {
		return false, err
	}
	// Not concluded from the answers to the writes: an accepted write does not
	// show that what is stored matches the input.
	_, differs, err = compare(ctx, c, out, desired)
	return differs, err
}

func compare(ctx context.Context, c *consul, out io.Writer, desired input) (changes []change, differs bool, err error) {
	current, err := c.readAll(ctx)
	if err != nil {
		return nil, false, err
	}
	changes, unmanaged := plan(current, desired)
	fmt.Fprintf(out, "%s: %d change(s), %d unmanaged\n", c.addr, len(changes), len(unmanaged))
	for _, change := range changes {
		fmt.Fprintln(out, change)
	}
	for _, resource := range unmanaged {
		fmt.Fprintln(out, "unmanaged", resource)
	}
	return changes, len(changes)+len(unmanaged) > 0, nil
}

func applyChanges(ctx context.Context, c *consul, changes []change) error {
	for _, change := range changes {
		if err := c.apply(ctx, change); err != nil {
			return fmt.Errorf("%s: %w", change, err)
		}
	}
	return nil
}
