package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

var (
	errInvalidSubCommand = errors.New("invalid sub-command specified")
	errNoServerSpecified = errors.New("you have to specify the remote server")
	errInvalidHTTPMethod = errors.New("invalid HTTP method: allowed GET, POST, HEAD")
)

func handleHTTP(w io.Writer, args []string) error {
	var verb string
	fs := flag.NewFlagSet("http", flag.ContinueOnError)
	fs.SetOutput(w)
	fs.StringVar(&verb, "verb", "GET", "HTTP method (GET, POST, HEAD)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	verb = strings.ToUpper(verb)
	if verb != "GET" && verb != "POST" && verb != "HEAD" {
		return errInvalidHTTPMethod
	}
	if fs.NArg() != 1 {
		return errNoServerSpecified
	}
	fmt.Fprintf(w, "Executing %s request to %s\n", verb, fs.Arg(0))
	return nil
}

func handleGRPC(w io.Writer, args []string) error {
	var method, body string
	fs := flag.NewFlagSet("grpc", flag.ContinueOnError)
	fs.SetOutput(w)
	fs.StringVar(&method, "method", "", "gRPC method to call")
	fs.StringVar(&body, "body", "{}", "JSON body")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errNoServerSpecified
	}
	fmt.Fprintf(w, "Executing gRPC call %s on %s with body %s\n", method, fs.Arg(0), body)
	return nil
}

func handleCommand(w io.Writer, args []string) error {
	if len(args) < 1 {
		return errInvalidSubCommand
	}
	switch args[0] {
	case "http":
		return handleHTTP(w, args[1:])
	case "grpc":
		return handleGRPC(w, args[1:])
	default:
		return errInvalidSubCommand
	}
}

func getNameWithTimeout(ctx context.Context, r io.Reader, w io.Writer) (string, error) {
	fmt.Fprintln(w, "Your name please?")
	ch := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(r)
		if scanner.Scan() {
			ch <- strings.TrimSpace(scanner.Text())
		}
	}()
	select {
	case <-ctx.Done():
		return "Default User", ctx.Err()
	case name := <-ch:
		return name, nil
	}
}

func main() {
	if err := handleCommand(os.Stdout, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
