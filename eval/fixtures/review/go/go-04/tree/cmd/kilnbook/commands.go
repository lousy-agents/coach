package main

import (
	"fmt"
	"strconv"

	"example.com/kilnbook/internal/pottery"
	"example.com/kilnbook/internal/studio"
)

// commands execute what a member wants and return the text to print.
var commands = map[string]func(desk *studio.Desk, args []string) (string, error){
	"add":    add,
	"list":   list,
	"move":   move,
	"remove": remove,
}

func add(desk *studio.Desk, args []string) (string, error) {
	if len(args) != 2 {
		return "", errUsage
	}
	size, err := pottery.ParseSize(args[1])
	if err != nil {
		return "", fmt.Errorf("%w; %w", err, errUsage)
	}
	p, err := desk.Add(args[0], size)
	if err != nil {
		return "", err
	}
	return fmt.Sprintln(p.Number), nil
}

func list(desk *studio.Desk, args []string) (string, error) {
	all := len(args) == 1 && args[0] == "all"
	if len(args) > 0 && !all {
		return "", errUsage
	}
	pieces, err := desk.Pieces(all)
	return formatPieces(pieces), err
}

func move(desk *studio.Desk, args []string) (string, error) {
	if len(args) != 2 {
		return "", errUsage
	}
	n, err := number(args[0])
	if err != nil {
		return "", err
	}
	stage, err := pottery.ParseStage(args[1])
	if err != nil {
		return "", fmt.Errorf("%w; %w", err, errUsage)
	}
	return "", desk.Move(n, stage)
}

func remove(desk *studio.Desk, args []string) (string, error) {
	if len(args) != 1 {
		return "", errUsage
	}
	n, err := number(args[0])
	if err != nil {
		return "", err
	}
	return "", desk.Remove(n)
}

func number(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%q is not the number of a piece; %w", s, errUsage)
	}
	return n, nil
}
