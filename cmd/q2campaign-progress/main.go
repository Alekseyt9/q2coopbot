// q2campaign-progress replays a campaign JSONL or JSONL.gz trace. Use stdin
// for other compression formats after decompression.
package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"q2coopbot/internal/bot"
)

func replay(r io.Reader, out io.Writer) error {
	var watch bot.CampaignProgress
	var coverage bot.CampaignCoverage
	scan := bufio.NewScanner(r)
	scan.Buffer(make([]byte, 64<<10), 32<<20)
	enc := json.NewEncoder(out)
	rows, events := 0, 0
	for scan.Scan() {
		rows++
		var f bot.CampaignProgressFrame
		if err := json.Unmarshal(scan.Bytes(), &f); err != nil {
			return fmt.Errorf("line %d: %w", rows, err)
		}
		if f.Map == "" || f.Frame <= 0 || f.Command.Msec == 0 {
			return fmt.Errorf("line %d: missing map, frame or sent command", rows)
		}
		e := watch.Observe(f)
		if alert := coverage.Observe(f); e == nil {
			e = alert
		}
		if e != nil {
			if err := enc.Encode(e); err != nil {
				return err
			}
			events++
		}
	}
	if err := scan.Err(); err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("empty trace")
	}
	fmt.Fprintf(os.Stderr, "frames=%d events=%d\n", rows, events)
	return nil
}

func run() error {
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: q2campaign-progress <trace.jsonl[.gz] | ->")
	}
	name := os.Args[1]
	if name == "-" {
		return replay(os.Stdin, os.Stdout)
	}
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	if strings.HasSuffix(name, ".gz") {
		r, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer r.Close()
		return replay(r, os.Stdout)
	}
	return replay(f, os.Stdout)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
