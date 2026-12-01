// Command wst-spike is a throwaway research binary for the wst build epic.
//
// It proves the single uncertain layer in pure Go (stdlib only): the Firebase
// token exchange, and reading one service's order of service from Firestore.
//
// Usage:
//
//	wst-spike [serviceId]
//
// With no argument it lists the upcoming services and uses the first one. It
// reads the weAuthToken from token.txt (as produced by get_token.py).
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
)

const tokenFile = "token.txt"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	weToken, err := loadToken(tokenFile)
	if err != nil {
		return err
	}
	if exp, err := TokenExpiry(weToken); err == nil {
		left := time.Until(exp).Round(time.Minute)
		if left <= 0 {
			return fmt.Errorf("token in %s expired %s ago — refresh it first (python get_token.py)", tokenFile, (-left).String())
		}
		fmt.Printf("Token valid, expires in ~%s\n", left)
	}

	client := NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	fmt.Println("Authenticating (Firebase exchange)...")
	sess, err := client.FirebaseAuth(ctx, weToken)
	if err != nil {
		return err
	}
	fmt.Printf("  project: %s\n  Firebase ID token acquired (%d chars)\n", sess.ProjectID, len(sess.IDToken))

	serviceID := ""
	if len(args) > 0 {
		serviceID = args[0]
	} else {
		services, err := client.ListServices(ctx, weToken)
		if err != nil {
			return fmt.Errorf("list services: %w", err)
		}
		if len(services) == 0 {
			return fmt.Errorf("no upcoming services found; pass a service id explicitly")
		}
		fmt.Printf("\nUpcoming services (%d):\n", len(services))
		for _, s := range services {
			when := "?"
			if len(s.Times) > 0 {
				when = s.Times[0]
			}
			fmt.Printf("  %s  %s  %s\n", s.ID, when, s.Name)
		}
		serviceID = services[0].ID
		fmt.Printf("\nUsing first service: %s\n", serviceID)
	}

	fmt.Printf("\nFetching cuelist %s ...\n", serviceID)
	doc, err := client.GetCuelist(ctx, sess, serviceID)
	if err != nil {
		return err
	}

	cues := ExtractCues(doc)
	fmt.Printf("\nOrder of service: %d cue(s)\n", len(cues))
	for _, c := range cues {
		name := c.Name
		if name == "" {
			name = "(" + c.Type + ")"
		}
		fmt.Printf("  %2d. %s\n", c.Order, name)
	}

	if IsEmptyOrderOfService(doc) {
		fmt.Println("\n=> EMPTY order of service (no data.cues) — candidate for apply-example-order.")
	} else {
		fmt.Println("\n=> Order of service present.")
	}
	return nil
}

func loadToken(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w (run python get_token.py)", path, err)
	}
	t := strings.TrimSpace(string(b))
	if t == "" {
		return "", fmt.Errorf("%s is empty (run python get_token.py)", path)
	}
	return t, nil
}
