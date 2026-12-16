// Notturno: always-on runner for your coding agents. Everything is in internal/app; see README.md.
package main

import "github.com/zofe/notturno/internal/app"

var version = "dev" // set by the release build: -ldflags "-X main.version=0.2.0"

func main() { app.Main(version) }
