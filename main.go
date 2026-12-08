// Command indrava-quickstart: list channels, upload media, schedule a post.
package main

import (
	"fmt"
	"os"
	"time"
)

const usage = `usage:
  go run . channels
  go run . upload <file>
  go run . schedule "<text>" [file]`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf(usage)
	}
	c, err := NewClient()
	if err != nil {
		return err
	}
	switch args[0] {
	case "channels":
		list, err := c.Channels()
		for _, ch := range list {
			fmt.Printf("%s  %-12s %s  [%s]\n", ch.ID, ch.Provider, ch.Name, ch.Status)
		}
		return err
	case "upload":
		if len(args) < 2 {
			return fmt.Errorf(usage)
		}
		id, err := c.Upload(args[1])
		fmt.Println("Uploaded: media id", id)
		return err
	case "schedule":
		if len(args) < 2 {
			return fmt.Errorf(usage)
		}
		return schedule(c, args[1], args[2:])
	}
	return fmt.Errorf(usage)
}

func schedule(c *Client, text string, files []string) error {
	list, err := c.Channels()
	if err != nil {
		return err
	}
	var channel *Channel
	for i := range list {
		if list[i].Status == "active" {
			channel = &list[i]
			break
		}
	}
	if channel == nil {
		return fmt.Errorf("no active channel: connect one in the app first")
	}
	var media []string
	for _, f := range files {
		id, err := c.Upload(f)
		if err != nil {
			return err
		}
		media = append(media, id)
	}
	when := time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339)
	id, err := c.SavePost(SavePost{
		Action:         "schedule", // needs the posts:publish scope; "draft" does not
		ScheduledAt:    when,
		Parts:          []Part{{Text: text, MediaIDs: media}},
		Targets:        []Target{{ChannelID: channel.ID}},
		IdempotencyKey: "quickstart-" + text[:min(len(text), 40)],
	})
	if err == nil {
		fmt.Printf("Scheduled post %s on %s for %s\n", id, channel.Name, when)
	}
	return err
}
