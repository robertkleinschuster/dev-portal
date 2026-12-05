package main

import (
	"fmt"
	"regexp"
	"time"

	"github.com/robertkleinschuster/dev-portal/internal/asc"
	"github.com/robertkleinschuster/dev-portal/internal/config"
	"github.com/robertkleinschuster/dev-portal/internal/devices"
)

// syncDevices reads the account's devices into devices.json (what the portal page lists).
func syncDevices(c *asc.Client) (*devices.Cache, error) {
	list, err := c.Devices()
	if err != nil {
		return nil, err
	}
	cache := &devices.Cache{Updated: time.Now().UTC().Truncate(time.Second)}
	for _, d := range list {
		a := d.Attributes
		cache.Devices = append(cache.Devices, devices.Device{ID: d.ID, Name: a.Name, UDID: a.UDID, Model: a.Model,
			Class: a.DeviceClass, Platform: a.Platform, Status: a.Status})
	}
	return cache, cache.Save()
}

func printDevices(cache *devices.Cache) {
	for _, d := range cache.Devices {
		mark := " "
		if d.IOS() {
			mark = "*"
		}
		fmt.Printf("%s %-10s %-8s %-28s %-24s %s\n", mark, d.ID, d.Class, d.Name, d.Model, d.UDID)
	}
	fmt.Println("* = in iOS development profiles")
}

// UDIDs: 00008101-0123456789ABCDEF (since 2018) or 40 hex digits (older devices).
var udidPattern = regexp.MustCompile(`^([0-9A-Fa-f]{8}-[0-9A-Fa-f]{16}|[0-9A-Fa-f]{40})$`)

func devicesCmd(cfg *config.Config, args []string) error {
	c, err := asc.Load(cfg.ASCKey)
	if err != nil {
		return err
	}
	if len(args) == 0 || args[0] == "sync" || args[0] == "list" {
		cache, err := syncDevices(c)
		if err != nil {
			return err
		}
		printDevices(cache)
		return nil
	}
	if args[0] != "add" || len(args) != 3 {
		return fmt.Errorf("devices add UDID NAME")
	}
	udid, name := args[1], args[2]
	if !udidPattern.MatchString(udid) {
		return fmt.Errorf("%q is not a UDID", udid)
	}
	cache, err := syncDevices(c)
	if err != nil {
		return err
	}
	if d := cache.ByUDID(udid); d != nil {
		fmt.Printf("already registered as %q (%s, %s)\n", d.Name, d.Class, d.Status)
	} else {
		d, err := c.RegisterDevice(name, udid)
		if err != nil {
			return err
		}
		fmt.Printf("registered %q (%s)\n", d.Attributes.Name, d.ID)
		if cache, err = syncDevices(c); err != nil {
			return err
		}
	}
	managed, err := loadManaged()
	if err != nil {
		return err
	}
	if len(managed) == 0 {
		fmt.Println("no managed profiles (profiles.json) to renew")
		return nil
	}
	if err := renew(cfg, c, cache, managed); err != nil {
		return err
	}
	fmt.Println("next: rebuild and publish the apps so their builds carry the new profile")
	return nil
}
