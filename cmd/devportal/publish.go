package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/robertkleinschuster/dev-portal/internal/config"
	"github.com/robertkleinschuster/dev-portal/internal/store"
)

func publish(cfg *config.Config, args []string) error {
	var file string
	var notes *string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "--notes", "--notes-file":
			if i+1 >= len(args) {
				return fmt.Errorf("%s needs a value", a)
			}
			i++
			text := args[i]
			if a == "--notes-file" {
				b, err := os.ReadFile(args[i])
				if err != nil {
					return err
				}
				text = string(b)
			}
			if text = strings.TrimSpace(text); text != "" {
				notes = &text
			}
		default:
			if strings.HasPrefix(a, "--") || file != "" {
				return fmt.Errorf("unexpected %q", a)
			}
			file = a
		}
	}
	if file == "" {
		return fmt.Errorf("publish: which .ipa?")
	}
	r, err := store.Store{Dir: cfg.AppsDir()}.Publish(file, notes)
	if err != nil {
		return err
	}
	fmt.Printf("published %s %s (%s): %d devices, profile until %s\n", r.Name, r.Version, r.Build,
		len(r.Profile.Devices), r.Profile.Expires.Format("2006-01-02"))
	var portal struct{ URL string }
	if ok, _ := config.ReadJSON(config.File("portal.json"), &portal); ok {
		fmt.Printf("%sapps/%s\n", portal.URL, r.Bundle)
	}
	return nil
}

func rollback(cfg *config.Config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("rollback: BUNDLE-ID")
	}
	r, err := store.Store{Dir: cfg.AppsDir()}.Rollback(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("%s: offering %s (%s) again\n", r.Name, r.Version, r.Build)
	return nil
}

func apps(cfg *config.Config) error {
	s := store.Store{Dir: cfg.AppsDir()}
	list, err := s.List()
	if err != nil {
		return err
	}
	for _, r := range list {
		_, prev, _ := s.Get(r.Bundle)
		line := fmt.Sprintf("%-28s %-24s %s (%s)  %s", r.Bundle, r.Name, r.Version, r.Build, r.Published.Local().Format("2006-01-02 15:04"))
		if prev != nil {
			line += fmt.Sprintf("  [previous %s (%s)]", prev.Version, prev.Build)
		}
		fmt.Println(line)
	}
	return nil
}
