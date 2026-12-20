package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/config"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/logging"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

const healthcheckTimeout = 5 * time.Second

func healthcheck() int {
	port, err := config.PortFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bigrag: healthcheck: %v\n", err)
		return 1
	}
	up, err := isUp(port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bigrag: healthcheck: %v\n", err)
		return 1
	}
	if !up {
		return 1
	}
	return 0
}

func isUp(port uint16) (bool, error) {
	client := http.Client{Timeout: healthcheckTimeout}
	resp, err := client.Get("http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(int(port))) + "/up")
	if err != nil {
		return false, err
	}
	resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300, nil
}

func setupCode() int {
	secret, err := config.SecretKeyFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bigrag: %v\n", err)
		return logging.ExitConfig
	}
	return printLine(auth.SetupCode(secret))
}

func resetPassword(email string) int {
	password, err := readNewPassword()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bigrag: %v\n", err)
		return 1
	}
	ctx := context.Background()
	url, err := config.DatabaseURLFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "bigrag: %v\n", err)
		return 1
	}
	st, err := store.Open(ctx, url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bigrag: %v\n", err)
		return 1
	}
	err = setPassword(ctx, st, email, password)
	st.Close()
	var invalid form.FieldErrors
	switch {
	case err == nil:
		return printLine(fmt.Sprintf("Set a new password for %s; their sessions are signed out.", email))
	case errors.As(err, &invalid):
		fmt.Fprintf(os.Stderr, "bigrag: the password %s\n", invalid["password"][0])
		return exitUsage
	case errors.Is(err, errNoUser):
		fmt.Fprintln(os.Stderr, "bigrag: no user has that email address")
		return 1
	}
	fmt.Fprintf(os.Stderr, "bigrag: %v\n", err)
	return 1
}

func readNewPassword() (string, error) {
	stdin := bufio.NewReader(os.Stdin)
	if !logging.IsTerminal(os.Stdin) {
		password, err := readSecretLine(stdin)
		if errors.Is(err, io.EOF) {
			return "", errors.New("no password on stdin: pipe one in, or run with: docker compose exec bigrag bigrag reset-password <email>")
		}
		return password, err
	}
	if stty("-echo") {
		defer stty("echo")
	} else {
		fmt.Fprintln(os.Stderr, "bigrag: can't hide what you type; it will show")
	}
	fmt.Fprint(os.Stderr, "New password: ")
	first, err := readSecretLine(stdin)
	if errors.Is(err, io.EOF) {
		return "", errors.New("no password given")
	}
	if err != nil {
		return "", err
	}
	fmt.Fprint(os.Stderr, "\nAgain: ")
	second, err := readSecretLine(stdin)
	if errors.Is(err, io.EOF) {
		return "", errors.New("no password given")
	}
	if err != nil {
		return "", err
	}
	fmt.Fprintln(os.Stderr)
	if first != second {
		return "", errors.New("the two passwords don't match")
	}
	return first, nil
}

func readSecretLine(stdin *bufio.Reader) (string, error) {
	line, err := stdin.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read the password: %w", err)
	}
	if line == "" {
		return "", io.EOF
	}
	if trimmed, ok := strings.CutSuffix(line, "\n"); ok {
		line = strings.TrimSuffix(trimmed, "\r")
	}
	return line, nil
}

func stty(setting string) bool {
	command := exec.Command("stty", setting)
	command.Stdin = os.Stdin
	return command.Run() == nil
}

func printTypes() int {
	if _, err := io.WriteString(os.Stdout, model.Typescript()); err != nil {
		fmt.Fprintf(os.Stderr, "bigrag: write the types: %v\n", err)
		return 1
	}
	return 0
}

func printLine(value string) int {
	if _, err := fmt.Fprintln(os.Stdout, value); err != nil {
		fmt.Fprintf(os.Stderr, "bigrag: %v\n", err)
		return 1
	}
	return 0
}
