package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/bigint/rag.computer/server/config"
	"github.com/bigint/rag.computer/server/mcp"
)

const exitUsage = 2

const commandList = `Commands:
  serve           serve bigRAG (the default)
  worker          run the background work without serving HTTP
  setup-code      print the code that opens first run
  reset-password  set a user's password from stdin and sign out their sessions
  types           print the API's types as TypeScript
  healthcheck     exit 0 when this server's /up answers, else 1
  mcp             serve bigRAG's tools over MCP on stdio

Run 'bigrag <command> -h' for a command's own help.
`

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	flags := flag.NewFlagSet("bigrag", flag.ContinueOnError)
	version := flags.Bool("version", false, "print the version and exit")
	flags.Usage = func() {
		out := flags.Output()
		fmt.Fprint(out, "Usage: bigrag [-version] [command]\n\n")
		fmt.Fprint(out, "bigRAG, a self-hosted retrieval platform. With no command, it serves.\n\n")
		fmt.Fprint(out, commandList)
		fmt.Fprint(out, "\nFlags:\n")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return exitUsage
	}
	if *version {
		fmt.Printf("bigrag %s\n", config.Version())
		return 0
	}
	if flags.NArg() == 0 {
		return runServe()
	}
	name, rest := flags.Arg(0), flags.Args()[1:]
	switch name {
	case "serve":
		cmd := newCommand("serve", "serve", "Serves bigRAG. It is the default when no command is given.")
		if code, ok := cmd.parse(rest, 0); !ok {
			return code
		}
		return runServe()
	case "setup-code":
		cmd := newCommand("setup-code", "setup-code", "Prints the code that opens first run.")
		if code, ok := cmd.parse(rest, 0); !ok {
			return code
		}
		return setupCode()
	case "worker":
		cmd := newCommand("worker", "worker", "Runs the background work (ingestion, webhooks, connectors) without serving HTTP.")
		if code, ok := cmd.parse(rest, 0); !ok {
			return code
		}
		return runWorker()
	case "reset-password":
		cmd := newCommand("reset-password", "reset-password <email>",
			"Sets the password of the user with this email address from stdin and signs out their sessions.")
		if code, ok := cmd.parse(rest, 1); !ok {
			return code
		}
		return resetPassword(cmd.flags.Arg(0))
	case "types":
		cmd := newCommand("types", "types", "Prints the API's types as TypeScript.")
		if code, ok := cmd.parse(rest, 0); !ok {
			return code
		}
		return printTypes()
	case "healthcheck":
		cmd := newCommand("healthcheck", "healthcheck", "Exits 0 when this server's /up answers, else 1.")
		if code, ok := cmd.parse(rest, 0); !ok {
			return code
		}
		return healthcheck()
	case "mcp":
		return mcp.RunStdio(rest)
	}
	fmt.Fprintf(flags.Output(), "unknown command %q\n", name)
	flags.Usage()
	return exitUsage
}

type command struct {
	flags *flag.FlagSet
}

func newCommand(name, usage, about string) command {
	flags := flag.NewFlagSet("bigrag "+name, flag.ContinueOnError)
	flags.Usage = func() {
		out := flags.Output()
		fmt.Fprintf(out, "Usage: bigrag %s\n\n%s\n", usage, about)
		hasFlags := false
		flags.VisitAll(func(*flag.Flag) { hasFlags = true })
		if hasFlags {
			fmt.Fprint(out, "\nFlags:\n")
			flags.PrintDefaults()
		}
	}
	return command{flags: flags}
}

func (c command) parse(args []string, want int) (code int, ok bool) {
	if err := c.flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, false
		}
		return exitUsage, false
	}
	switch got := c.flags.NArg(); {
	case got > want:
		return c.usageError(fmt.Sprintf("unexpected argument %q", c.flags.Arg(want))), false
	case got < want:
		return c.usageError("missing an argument"), false
	}
	return 0, true
}

func (c command) usageError(problem string) int {
	fmt.Fprintln(c.flags.Output(), problem)
	c.flags.Usage()
	return exitUsage
}
