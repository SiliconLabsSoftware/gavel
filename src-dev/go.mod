module silabs/gavel/gavel-dev

go 1.22.5

require github.com/spf13/cobra v1.10.2

require (
	github.com/cavaliergopher/grab/v3 v3.0.1 // indirect
	golang.org/x/exp v0.0.0-20240531132922-fd00a4e0eefc // indirect
	golang.org/x/sys v0.20.0 // indirect
	golang.org/x/term v0.20.0 // indirect
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	silabs/wing v0.0.0
)

replace silabs/wing => ../wing-go
