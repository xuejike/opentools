module github.com/xuejike/opentools

go 1.27.4

require (
	github.com/BurntSushi/toml v1.6.0
	github.com/egoist/mygo v0.11.1
	github.com/mozillazg/go-pinyin v0.20.0
	github.com/spf13/cobra v1.10.2
	github.com/tetratelabs/wazero v1.12.0
	github.com/xuejike/mygo-dsl v0.0.0-20261209063529-cda08b67c09a
	github.com/xuejike/opentools/plugins/marketplace v0.0.0
	github.com/xuejike/opentools/plugins/settings v0.0.0
	github.com/xuejike/opentools/plugins/uitest v0.0.0
	golang.org/x/mod v0.44.0
	golang.org/x/sys v0.50.0
	modernc.org/sqlite v1.34.5
)

require (
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/ncruces/go-strftime v0.1.9 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	golang.org/x/image v0.48.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	modernc.org/libc v1.55.3 // indirect
	modernc.org/mathutil v1.6.0 // indirect
	modernc.org/memory v1.8.0 // indirect
)

replace github.com/xuejike/mygo-dsl => ../mygo-dsl

replace github.com/xuejike/opentools/plugins/settings => ./plugins/settings

replace github.com/xuejike/opentools/plugins/calcpad => ./plugins-market/calcpad

replace github.com/xuejike/opentools/plugins/dev/devconsole => ./plugins/dev/devconsole

replace github.com/xuejike/opentools/plugins/devhost => ./plugins/devhost

replace github.com/xuejike/opentools/plugins/installer => ./plugins/installer

replace github.com/xuejike/opentools/plugins/jsontool => ./plugins-market/jsontool

replace github.com/xuejike/opentools/plugins/marketplace => ./plugins-market/marketplace

replace github.com/xuejike/opentools/plugins/ottest => ./plugins/ottest

replace github.com/xuejike/opentools/plugins/pluginui => ./plugins/pluginui

replace github.com/xuejike/opentools/plugins/uitest => ./plugins/uitest

replace github.com/xuejike/opentools/plugins/scheduler => ./plugins-market/scheduler
