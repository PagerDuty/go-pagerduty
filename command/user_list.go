package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/PagerDuty/go-pagerduty"
	"github.com/mitchellh/cli"
	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v2"
)

type UserList struct {
	Meta
}

func UserListCommand() (cli.Command, error) {
	return &UserList{}, nil
}

func (c *UserList) Help() string {
	helpText := `
	pd user list List users

	Options:

		 -query     Filter users with certain name
		 -team      Filter users by team id(s)
		 -include   Additional details to include

	`
	return strings.TrimSpace(helpText)
}

func (c *UserList) Synopsis() string {
	return "List users of your PagerDuty account, optionally filtered by a search query"
}

func (c *UserList) Run(args []string) int {
	var query string
	var teamIDs []string
	var includes []string

	flags := c.Meta.FlagSet("user list")
	flags.Usage = func() { fmt.Println(c.Help()) }
	flags.StringVar(&query, "query", "", "Show users whose names contain the query")
	flags.Var((*ArrayFlags)(&teamIDs), "team", "Filter users by team ids (can be specified multiple times)")
	flags.Var((*ArrayFlags)(&includes), "include", "Additional details to include (can be specified multiple times)")

	if err := flags.Parse(args); err != nil {
		log.Error(err)
		return -1
	}
	if err := c.Meta.Setup(); err != nil {
		log.Error(err)
		return -1
	}
	client := c.Meta.Client()
	opts := pagerduty.ListUsersOptions{
		Query:    query,
		TeamIDs:  teamIDs,
		Includes: includes,
	}
	if err := writeUsers(os.Stdout, client, opts); err != nil {
		log.Error(err)
		return -1
	}
	return 0
}

func writeUsers(w io.Writer, client *pagerduty.Client, opts pagerduty.ListUsersOptions) error {
	entry := 0
	for {
		resp, err := client.ListUsersWithContext(context.Background(), opts)
		if err != nil {
			return err
		}
		for _, user := range resp.Users {
			data, err := yaml.Marshal(user)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintf(w, "Entry:  %d\n%s\n", entry, data); err != nil {
				return err
			}
			entry++
		}
		if !resp.More {
			return nil
		}
		next := resp.Offset + resp.Limit
		if next <= opts.Offset {
			return fmt.Errorf("user list pagination did not advance past offset %d", opts.Offset)
		}
		opts.Offset = next
	}
}
