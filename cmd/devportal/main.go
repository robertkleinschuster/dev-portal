// devportal - the development portal: distributes self-built iOS/iPadOS apps to the owner's devices
// over the tailnet (README.md).
//
//	devportal serve                              run the server (the LaunchDaemon does this)
//	devportal status                             the portal's Tailscale node: logged in? its address, the login URL
//	devportal publish APP.ipa [--notes TEXT]     offer a build; the one before stays for a rollback
//	devportal rollback BUNDLE-ID                 offer the previous build again
//	devportal apps                               the published apps
//	devportal devices [sync]                     the account's devices (App Store Connect) -> devices.json
//	devportal devices add UDID NAME              register an iPhone/iPad and renew the managed profiles
//	devportal profile create BUNDLE-ID --name N --out FILE [--app-name A]
//	                                             App ID (if new) + development profile for all devices
//	devportal profile renew [BUNDLE-ID...]       recreate managed profiles with every device
//	devportal profile list                       the managed profiles and what they cover
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/robertkleinschuster/dev-portal/internal/config"
	"github.com/robertkleinschuster/dev-portal/internal/server"
)

func usage() {
	fmt.Fprint(os.Stderr, `usage: devportal serve | status
       devportal publish APP.ipa [--notes TEXT | --notes-file FILE]
       devportal rollback BUNDLE-ID
       devportal apps
       devportal devices [sync] | devices add UDID NAME
       devportal profile create BUNDLE-ID --name NAME --out FILE [--app-name NAME]
       devportal profile renew [BUNDLE-ID...] | profile list
`)
	os.Exit(2)
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "devportal: %v\n", err)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cfg, err := config.Load()
	if err != nil {
		fail(err)
	}
	args := os.Args[2:]
	switch os.Args[1] {
	case "serve":
		log.SetFlags(log.LstdFlags)
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
		defer stop()
		if err := server.New(cfg).Run(ctx); err != nil {
			fail(err)
		}
	case "status":
		err = status(cfg)
	case "publish":
		err = publish(cfg, args)
	case "rollback":
		err = rollback(cfg, args)
	case "apps":
		err = apps(cfg)
	case "devices":
		err = devicesCmd(cfg, args)
	case "profile":
		err = profileCmd(cfg, args)
	default:
		usage()
	}
	if err != nil {
		fail(err)
	}
}
