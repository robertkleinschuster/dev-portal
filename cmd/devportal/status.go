package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/config"
	"github.com/robertkleinschuster/dev-portal/internal/node"
)

// status prints the portal's Tailscale node as the running portal last saw it (<data>/node.json), and
// what to do while it isn't logged in.
func status(cfg *config.Config) error {
	st, ok, err := node.ReadStatus(cfg.NodeStatus())
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("no node status yet (%s) - is the service running? tools/service status", cfg.NodeStatus())
	}
	fmt.Printf("node:     %s (%s, since %s)\n", cfg.NodeName, st.State, st.Updated.Local().Format(time.DateTime))
	if st.Name != "" {
		fmt.Printf("name:     %s  %s\n", st.Name, strings.Join(st.IPs, " "))
		fmt.Printf("tags:     %s\n", strings.Join(st.Tags, " "))
	}
	if st.Running() {
		fmt.Printf("portal:   https://%s/  (http://%s/ redirects)\n", st.Name, cfg.NodeName)
	}
	var portal struct{ URL string }
	if ok, _ := config.ReadJSON(config.File("portal.json"), &portal); ok {
		fmt.Printf("builds:   %s  (portal.json)\n", portal.URL)
	}
	var moved struct {
		At     time.Time
		Device string
	}
	if ok, _ := config.ReadJSON(cfg.Moved(), &moved); ok {
		fmt.Printf("moved:    %s, first reached by %s\n", moved.At.Local().Format(time.DateTime), moved.Device)
	} else if st.Running() {
		fmt.Println("moved:    not yet - open the portal on an iPhone/iPad at the address above")
	}
	for _, h := range st.Health {
		fmt.Printf("health:   %s\n", h)
	}
	if st.Error != "" {
		fmt.Printf("error:    %s\n", st.Error)
	}
	if !st.Running() {
		key := config.File("authkey")
		if _, err := os.Stat(key); err == nil && len(st.Health) > 0 {
			fmt.Printf("login:    the auth key in %s was refused (health above) - fix the tailnet policy or the\n"+
				"          key's tags (README \"The portal's node\"); it is tried again every 5 minutes\n", key)
		} else if err == nil {
			fmt.Printf("login:    auth key present (%s) - the node uses it within a minute\n", key)
		} else {
			fmt.Printf("login:    put a tagged auth key (%s) in %s (chmod 600; README \"The portal's node\")\n",
				strings.Join(cfg.NodeTags, ","), key)
			if st.AuthURL != "" {
				fmt.Printf("          or open %s\n", st.AuthURL)
			}
		}
	}
	return nil
}
