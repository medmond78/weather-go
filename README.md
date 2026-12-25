# weather

[![make-all](https://github.com/genuinetools/weather/workflows/make%20all/badge.svg)](https://github.com/genuinetools/weather/actions?query=workflow%3A%22make+all%22)
[![make-image](https://github.com/genuinetools/weather/workflows/make%20image/badge.svg)](https://github.com/genuinetools/weather/actions?query=workflow%3A%22make+image%22)
[![GoDoc](https://img.shields.io/badge/godoc-reference-5272B4.svg?style=for-the-badge)](https://godoc.org/github.com/genuinetools/weather)
[![Github All Releases](https://img.shields.io/github/downloads/genuinetools/weather/total.svg?style=for-the-badge)](https://github.com/genuinetools/weather/releases)

Weather via the command line. Uses the [Open-Meteo](https://open-meteo.com) API, so it needs no API key or server.

![Screenshot](screenshot.png)

<!-- START doctoc generated TOC please keep comment here to allow auto update -->
<!-- DON'T EDIT THIS SECTION, INSTEAD RE-RUN doctoc TO UPDATE -->
**Table of Contents**

- [Installation](#installation)
- [Usage](#usage)
  - [Examples](#examples)
- [Data Sources](#data-sources)
- [Contributing](#contributing)
    - [Makefile Usage](#makefile-usage)

<!-- END doctoc generated TOC please keep comment here to allow auto update -->

## Installation

Build from source, which needs [Go](https://go.dev):

```console
$ make build
$ ./weather
```

The upstream `genuinetools/weather` releases and packages use the Dark Sky API,
which shut down in 2023, so they no longer work.

## Usage

```console
$ weather -h
weather -  Weather forecast via the command line.

Usage: weather <command>

Flags:

  -c             Get location for the ssh client (shorthand) (default: false)
  --client       Get location for the ssh client (default: false)
  -d             No. of days to get forecast (shorthand) (default: 0)
  --days         No. of days to get forecast (default: 0)
  --hide-icon    Hide the weather icons from being output (default: false)
  --json         Print the forecast as JSON (default: false)
  -l             Location to get the weather (shorthand) (default: <none>)
  --location     Location to get the weather (default: <none>)
  --no-forecast  Hide the forecast for the next 16 hours (default: false)
  -u             System of units (shorthand) (e.g. auto, us, si, ca, uk2) (default: auto)
  --units        System of units (e.g. auto, us, si, ca, uk2) (default: auto)

Commands:

  version  Show the version information.
```

### Examples

```bash
# get the current weather in your current location
$ weather

# change the units to metric
$ weather -l "Paris, France" -u si

# it will auto guess the units though so changing
# the location to paris will change the units to `si`
$ weather -l "Paris, France"

# get three days forecast for NY
$ weather -l 10028 -d 3

# or you can autolocate and get three days forecast
$ weather -d 3

# get the weather without the icon
$ weather -l "New York, NY" --hide-icon
#
# Current weather is Rain in New York in New York for December 24 at 8:45pm EST
# The temperature is 61.3°F, but it feels like 60.4°F
#
#   Ugh! The dew point is 60.10°F
#   Ick! The humidity is 96.00%
#   The precipitation intensity of rain is 0.11 in/hr
#   The precipitation probability is 84%
#   The wind speed is 10.30 mph SSW
#   The cloud coverage is 100.00%
#   The visibility is 2.8 miles
#   The pressure is 1000.2 mbar
#
# Worst of the next 16 hours: Light Snow around 8am.
#
# Rain chance: ▆▆ ▆▆ ▇▇ ██ ▇▇ ▇▇ ▇▇ ▇▇ ▇▇ ▇▇ ▇▇ ▆▆ ▆▆ ▃▃ ▁▁
#              8p          12a         4a          8a
```

## Data Sources

- Forecasts and place lookups: [Open-Meteo](https://open-meteo.com), licensed
  under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The free API
  is for [non-commercial use](https://open-meteo.com/en/terms), up to 10,000
  calls a day.
- Location from your IP address, when `-l` is not given:
  [ipwho.is](https://ipwhois.io), up to 1,000 requests a day.

## Contributing

Please do!

#### Makefile Usage

```console
$ make help
all                            Runs a clean, build, fmt, lint, test, staticcheck, vet and install
build                          Builds a dynamic executable or package
bump-version                   Bump the version in the version file. Set BUMP to [ patch | major | minor ]
clean                          Cleanup any build binaries or packages
cover                          Runs go test with coverage
cross                          Builds the cross-compiled binaries, creating a clean directory structure (eg. GOOS/GOARCH/binary)
fmt                            Verifies all files have been `gofmt`ed
install                        Installs the executable or package
lint                           Verifies `golint` passes
release                        Builds the cross-compiled binaries, naming them in such a way for release (eg. binary-GOOS-GOARCH)
static                         Builds a static executable
staticcheck                    Verifies `staticcheck` passes
tag                            Create a new git tag to prepare to build a release
test                           Runs the go tests
vet                            Verifies `go vet` passes
```

[![Analytics](https://ga-beacon.appspot.com/UA-29404280-16/weather/README.md)](https://github.com/genuinetools/weather)
