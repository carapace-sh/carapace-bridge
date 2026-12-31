package bridge

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/spf13/cobra"
)

const maxDelegationDepth = 32

// guardDelegation bounds nested completion delegation: every spawn of a
// completion process increments `CARAPACE_DEPTH` in the environment of the
// child, and exceeding maxDelegationDepth returns an error message instead.
// Without it, a delegation cycle (e.g. carapace-bin#4041 where `docker build`
// bridged back into itself) fork-bombs the system. Self-embedding and mutual
// bridges remain unaffected as long as they stay below the cap.
func guardDelegation(c *carapace.Context) (carapace.Action, bool) {
	depth, _ := strconv.Atoi(c.Getenv("CARAPACE_DEPTH"))
	if depth >= maxDelegationDepth {
		return carapace.ActionMessage("completion delegation too deep"), true
	}
	c.Setenv("CARAPACE_DEPTH", strconv.Itoa(depth+1))
	return carapace.Action{}, false
}

// ActionCarapace bridges https://github.com/carapace-sh/carapace
func ActionCarapace(command ...string) carapace.Action {
	return actionCommand(command...)(func(command ...string) carapace.Action {
		return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if a, guarded := guardDelegation(&c); guarded {
				return a
			}

			args := []string{"_carapace", "export", ""}
			args = append(args, command[1:]...)
			args = append(args, c.Args...)
			args = append(args, c.Value)
			return carapace.ActionExecCommand(command[0], args...)(func(output []byte) carapace.Action {
				if string(output) == "" {
					return carapace.ActionValues()
				}
				return carapace.ActionImport(output)
			}).Invoke(c).ToA() // invoke with c so `CARAPACE_DEPTH` reaches the child
		})
	})
}

// ActionCarapaceBin bridges completions registered in carapace-bin
func ActionCarapaceBin(command ...string) carapace.Action {
	return actionCommand(command...)(func(command ...string) carapace.Action {
		return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if a, guarded := guardDelegation(&c); guarded {
				return a
			}

			cmd := "carapace"
			if executable, err := os.Executable(); err == nil && filepath.Base(executable) == "carapace" {
				cmd = executable // workaround for sandbox tests: directly call executable which was built with "go run"
			}

			args := []string{command[0], "export", ""}
			args = append(args, command[1:]...)
			args = append(args, c.Args...)
			args = append(args, c.Value)
			return carapace.ActionExecCommand(cmd, args...)(func(output []byte) carapace.Action {
				if string(output) == "" {
					return carapace.ActionFiles()
				}
				return carapace.ActionImport(output)
			}).Invoke(c).ToA() // invoke with c so `CARAPACE_DEPTH` reaches the child
		})
	})
}

// TODO could use some rework - e.g. name clashing might be a little annoying
func actionCommand(command ...string) func(f func(command ...string) carapace.Action) carapace.Action {
	return func(f func(s ...string) carapace.Action) carapace.Action {
		return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if len(command) > 0 {
				return f(command...)
			}

			cmd := &cobra.Command{DisableFlagParsing: true}
			carapace.Gen(cmd).Standalone()
			carapace.Gen(cmd).PositionalCompletion(
				carapace.Batch(
					carapace.ActionExecutables(),
					carapace.ActionFiles(),
				).ToA(),
			)
			carapace.Gen(cmd).PositionalAnyCompletion(
				carapace.ActionCallback(func(c carapace.Context) carapace.Action {
					return f(c.Args[0]).Shift(1)
				}),
			)
			return carapace.ActionExecute(cmd)
		})
	}
}

// ActionMacro bridges macros exposed with https://github.com/carapace-sh/carapace-bin
func ActionMacro(command ...string) carapace.Action {
	return actionCommand(command...)(func(command ...string) carapace.Action {
		return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
			if a, guarded := guardDelegation(&c); guarded {
				return a
			}

			args := []string{"_carapace", "macro"}
			args = append(args, command[1:]...)
			args = append(args, c.Args...)
			args = append(args, c.Value)

			switch len(append(command, c.Args...)) {
			case 1:
				return carapace.ActionExecCommand(command[0], "_carapace", "macro")(func(output []byte) carapace.Action {
					lines := strings.Split(string(output), "\n")
					return carapace.ActionValues(lines[:len(lines)-1]...).MultiParts(".")
				}).Invoke(c).ToA()
			default:
				return carapace.ActionExecCommand(command[0], args...)(func(output []byte) carapace.Action {
					return carapace.ActionImport(output)
				}).Invoke(c).ToA().Shift(1)
			}
		})
	})
}
