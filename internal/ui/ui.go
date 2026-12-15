package ui

import (
	"os"
	"strings"
)

type Kind int

const (
	Plain Kind = iota
	Success
	Warn
	Fail
	Note
	Ask
	Step
	Heading
	Title
	Welcome
)

type Option struct {
	Value, Label, Desc, Preview string
	Children                    []Option
}

func Options(values ...string) []Option {
	opts := make([]Option, len(values))
	for i, v := range values {
		opts[i] = Option{Value: v}
	}
	return opts
}

func (o Option) label() string {
	if o.Label != "" {
		return o.Label
	}
	return o.Value
}

type Line struct {
	Kind Kind
	Text string
}

type UI interface {
	Print(k Kind, lines ...string)
	Eprint(k Kind, lines ...string)
	Choose(header string, options ...Option) (value string, ok bool)
	Confirm(prompt string, defaultNo bool) (yes, cancelled bool)
	ConfirmList(header string, lines []Line, prompt string) (yes, cancelled bool)
	Input(placeholder, header string) (text string, ok bool)
	Write(header string) (text string, ok bool)
	Toggle(header string, items []Option, on []string, actions ...Option) (result []string, action string)
	Terminal() *os.File
	Close()
}

func New() UI {
	if os.Getenv("SMOKE_CHOICES") != "" {
		return newScript()
	}
	return newTerm()
}

func join(parts ...[]string) string {
	var all []string
	for _, p := range parts {
		all = append(all, p...)
	}
	return strings.Join(all, " ")
}

func onValues(items []Option, on map[string]bool) []string {
	var values []string
	for _, o := range items {
		if on[o.Value] {
			values = append(values, o.Value)
		}
	}
	return values
}
