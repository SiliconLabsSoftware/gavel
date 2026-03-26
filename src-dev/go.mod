module silabs/gavel/gavel-dev

go 1.25.6

require (
	github.com/spf13/cobra v1.10.2
	silabs/util v0.0.0-00010101000000-000000000000
)

require (
	github.com/Masterminds/semver/v3 v3.4.0 // indirect
	github.com/SiliconLabsSoftware/util-go v0.0.0-20260324161856-0221728c2241 // indirect
	github.com/cavaliergopher/grab/v3 v3.0.1 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	golang.org/x/exp v0.0.0-20260312153236-7ab1446f8b90 // indirect
	golang.org/x/sys v0.42.0 // indirect
	golang.org/x/term v0.41.0 // indirect
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	silabs/wing v0.0.0-00010101000000-000000000000 // indirect
)

replace silabs/wing => ../sdm/client-go

replace silabs/util => ../util-go
