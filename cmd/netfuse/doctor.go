package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"time"

	"netfuse/internal/engine"
)

// cmdDoctor tests every adapter on its own and says what is wrong. It needs no admin rights.
func cmdDoctor(args []string) {
	fs := flag.NewFlagSet("doctor", flag.ExitOnError)
	var c common
	c.register(fs)
	fs.Parse(args)
	found, skipped, err := c.nicsDetailed()
	if err != nil {
		die(err)
	}
	for _, n := range found {
		fmt.Println(describeNic(n))
		d := engine.Diagnose(n)
		if d.Internet {
			fmt.Printf("  internet: yes (%d ms)\n", d.RTT.Milliseconds())
		} else {
			fmt.Printf("  internet: no (%s)\n", d.Err)
		}
		fmt.Printf("  dns:      %s\n  result:   %s\n", yesNo(d.DNS), d.Verdict())
	}
	if len(found) == 0 {
		fmt.Println("No usable adapters found.")
	}
	for _, s := range skipped {
		fmt.Printf("skipped %s: %s\n", s.Name, s.Reason)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = net.DefaultResolver.LookupHost(ctx, "google.com")
	fmt.Printf("system DNS: %s\n", yesNo(err == nil))
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
