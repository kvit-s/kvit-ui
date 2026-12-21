module github.com/kvit-s/kvit-ui

go 1.27.3

require (
	github.com/ebitengine/purego v0.11.3
	github.com/go-text/typesetting v0.3.5
	github.com/godbus/dbus/v5 v5.2.2
	github.com/richardwilkes/canvas v0.3.2
	github.com/richardwilkes/toolbox/v2 v2.22.0
	github.com/richardwilkes/unison v0.126.0
	golang.org/x/image v0.48.0
	golang.org/x/net v0.63.0
	golang.org/x/sys v0.50.0
	golang.org/x/text v0.44.0
	rsc.io/qr v0.2.0
)

require (
	github.com/HugoSmits86/nativewebp v1.3.0 // indirect
	github.com/klauspost/cpuid/v2 v2.4.2 // indirect
	github.com/yuin/goldmark v1.8.7 // indirect
	github.com/zeebo/xxh3 v1.1.0 // indirect
)

// A folder private/, which is not published. ./... leaves it out.
ignore ./private
