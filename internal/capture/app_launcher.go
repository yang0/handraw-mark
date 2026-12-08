package capture

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var localURLRegex = regexp.MustCompile(`https?://(?:127\.0\.0\.1|localhost):\d+[^\s"']*`)

// LaunchWebApp starts a local command (e.g. `handraw.exe web --no-open --port 0`),
// waits until it prints a local http://127.0.0.1:<port> URL, and returns that URL
// along with a cleanup function to terminate the temporary process.
func LaunchWebApp(ctx context.Context, cmdArgs []string, timeout time.Duration) (string, func(), error) {
	if len(cmdArgs) == 0 {
		return "", nil, errors.New("empty launch command")
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}

	cmd := exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", nil, err
	}
	if err := cmd.Start(); err != nil {
		return "", nil, fmt.Errorf("start %s: %w", cmdArgs[0], err)
	}

	cleanup := func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		_ = cmd.Wait()
	}

	urlCh := make(chan string, 1)
	errCh := make(chan error, 1)
	var logs []string

	scanPipe := func(r io.Reader) {
		sc := bufio.NewScanner(r)
		for sc.Scan() {
			line := sc.Text()
			logs = append(logs, line)
			if m := localURLRegex.FindString(line); m != "" {
				// Trim trailing Chinese punctuation or periods if any.
				m = strings.TrimRight(m, "。.,;；)")
				select {
				case urlCh <- m:
				default:
				}
			}
		}
	}

	go scanPipe(stdout)
	go scanPipe(stderr)
	go func() {
		err := cmd.Wait()
		select {
		case errCh <- err:
		default:
		}
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case url := <-urlCh:
		// Give the local HTTP server a brief moment to accept requests.
		time.Sleep(250 * time.Millisecond)
		return url, cleanup, nil
	case err := <-errCh:
		return "", func() {}, fmt.Errorf("process exited before ready (%v): %s", err, strings.Join(logs, " | "))
	case <-timer.C:
		cleanup()
		return "", func() {}, fmt.Errorf("timed out waiting for web app URL after %v", timeout)
	case <-ctx.Done():
		cleanup()
		return "", func() {}, ctx.Err()
	}
}
